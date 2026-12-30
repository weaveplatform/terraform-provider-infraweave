"""Generate resource CRUD methods and the matching Terraform identity models."""

from list_resources import SCOPES


def members(name):
    required, optional, _ = SCOPES.get(name, ("", "", ""))
    return required.split() + optional.split()


def member(key):
    return "".join(part.title() for part in key.split("_"))


def identity_type(name):
    return (member(name) if members(name) else "") + "ResourceIdentity"


def write_identities(internal, header, fw, resources):
    folder = internal / "services/common/shared_models/v1"
    folder.mkdir(parents=True, exist_ok=True)
    text = header + f'package restV1\n\nimport "{fw}/types"\n'
    for name in [""] + sorted(k.removeprefix("spacelift_") for k in resources
                              if members(k.removeprefix("spacelift_"))):
        typ = identity_type(name)
        text += f'\n// {typ} identifies {name.replace("_"," ") or "a resource"} in Terraform.\n'
        text += f'type {typ} struct {{\n ID string `tfsdk:"id"`\n'
        for key in members(name):
            text += f' {member(key)} types.String `tfsdk:"{key}"`\n'
        text += "}\n"
    (folder / "resource_identity.go").write_text(text)


def context(action):
    return f"""ctx=tflog.SetField(ctx,constants.LogFieldTypeName,ResourceName)
 ctx=tflog.SetField(ctx,constants.LogFieldKind,constants.LogKindResource)
 ctx=tflog.SetField(ctx,constants.LogFieldOperation,constants.TfOperation{action})"""


def import_state(cls):
    return f"""
// ImportState seeds the identity and route parameters for the first refresh.
func(r *{cls}) ImportState(ctx context.Context,req f.ImportStateRequest,resp *f.ImportStateResponse){{
 {context("ImportState")}
 tflog.Debug(ctx,fmt.Sprintf("Starting ImportState method for: %s",ResourceName))
 if !crud.ImportIdentity(ctx,req,resp){{r.Client.ImportState(ctx,contract,req,resp)}}
 if resp.Diagnostics.HasError(){{return}}
 tflog.Debug(ctx,fmt.Sprintf("Finished ImportState Method: %s",ResourceName))
}}
"""


def emit(name, cls, schema, docs, replacement_only):
    model = cls + "Model"
    timeouts = schema.get("blockTypes", {}).get("timeouts", {}).get("block", {}).get("attributes", {})

    def timeout(action, source):
        key = action.lower()
        resolver = f'crud.TimeoutAttribute({source}.Timeouts,"{key}")' if key in timeouts else "nil"
        default = f"Default{action}Timeout"
        if action == "Create" and name in ("task", "run"):
            default = "DefaultRunTimeout"
        if action == "Delete" and name == "stack_destructor":
            default = "DefaultStackDeleteTimeout"
        return f"""ctx,cancel:=crud.HandleTimeout(ctx,{resolver},constants.{default},&resp.Diagnostics)
 if cancel==nil{{return}}
 defer cancel()"""

    def start(action):
        return f"""
{docs[action]}func(r *{cls}) {action}(ctx context.Context, req resource.{action}Request, resp *resource.{action}Response){{
"""

    def write(action):
        create = action == "Create"
        source = "object" if create else "plan"
        prior = "nil" if create else "&state"
        result = "createdResource" if create else "updatedResource"
        text = start(action)
        if create:
            text += f""" var object {model}

 {context(action)}
 tflog.Debug(ctx,fmt.Sprintf("Starting creation of resource: %s",ResourceName))

 resp.Diagnostics.Append(req.Plan.Get(ctx,&object)...)
"""
        else:
            text += f""" var plan {model}
 var state {model}

 {context(action)}
 resp.Diagnostics.Append(req.State.Get(ctx,&state)...)
 if resp.Diagnostics.HasError(){{return}}
 ctx=tflog.SetField(ctx,constants.LogFieldID,state.ID.ValueString())
 tflog.Debug(ctx,fmt.Sprintf("Updating %s with ID: %s",ResourceName,state.ID.ValueString()))

 resp.Diagnostics.Append(req.Plan.Get(ctx,&plan)...)
"""
        text += f""" if resp.Diagnostics.HasError(){{return}}

 {timeout(action,source)}
"""
        if not create and replacement_only:
            # ModifyPlan normally requests replacement. A direct Update RPC must
            # never write or refresh a resource without an update route.
            return text + """
 resp.Diagnostics.AddError("Replacement required","This resource has no update operation.")
}
"""
        text += f"""
 requestBody:=r.constructResource(ctx,&{source},{prior},req.Config,&resp.Diagnostics)
 if resp.Diagnostics.HasError(){{return}}

 {result},err:=r.Write(ctx,requestBody)
 if err!=nil{{
 errors.HandleRESTError(ctx,err,resp,constants.TfOperation{action},r.WritePermissions[constants.TfOperation{action}])
 return
 }}

 {source}.ID=types.StringValue({result}.ID)
"""
        if create:
            text += """
 ctx=tflog.SetField(ctx,constants.LogFieldID,object.ID.ValueString())
 tflog.Debug(ctx,fmt.Sprintf("Successfully created %s with ID: %s",ResourceName,object.ID.ValueString()))
"""
        for key, definition in schema.get("attributes", {}).items():
            if key in ("schedule_id", "attachment_id") or (definition.get("computed") and definition.get("sensitive")):
                text += f' if value,ok:={result}.Seed["{key}"];ok{{{source}.{member(key)}=types.StringValue(value)}}\n'
        text += f"""
 resp.Diagnostics.Append(resp.State.Set(ctx,&{source})...)
 if resp.Diagnostics.HasError(){{return}}
 resp.Diagnostics.Append(crud.SetIdentity(ctx,resp.Identity,{source}.fields())...)
 if resp.Diagnostics.HasError(){{return}}

 readReq:=resource.ReadRequest{{State:resp.State,ProviderMeta:req.ProviderMeta,Identity:resp.Identity}}
 resp.Diagnostics.Append(crud.SetPartialState(&resp.State)...)
 if resp.Diagnostics.HasError(){{return}}
 stateContainer:=&crud.{action}ResponseContainer{{{action}Response:resp}}

 opts:=crud.DefaultReadWithRetryOptions()
 opts.Operation=constants.TfOperation{action}
 opts.ResourceTypeName=ResourceName
 opts.ConsistencyPredicate=crud.AttributesMatchPredicate(req.Plan)

 err=crud.ReadWithRetry(ctx,r.Read,readReq,stateContainer,opts)
 if err!=nil{{
 resp.Diagnostics.AddError("Error reading resource state after {action.lower()}",fmt.Sprintf("Could not read resource state: %s: %s", ResourceName,err.Error()))
 return
 }}
"""
        if create and name in ("run","task"):
            text += """
 if err:=r.Wait(ctx,requestBody,createdResource);err!=nil{
 errors.HandleRESTError(ctx,err,resp,constants.TfOperationCreate,r.ReadPermissions)
 return
 }
"""
        if create:
            text += '\n tflog.Debug(ctx,fmt.Sprintf("Finished Create Method: %s",ResourceName))\n'
        else:
            text += '\n tflog.Debug(ctx,fmt.Sprintf("Finished updating %s with ID: %s",ResourceName,state.ID.ValueString()))\n'
        return text + "}\n"

    extra = "".join(f" identity.{member(k)}=object.{member(k)}\n" for k in members(name))
    # Importing an attachment by parent identifiers may resolve a canonical remote ID.
    reconcile = ""
    if name in ("context_attachment","policy_attachment","aws_integration_attachment",
                "azure_integration_attachment","stack_dependency","stack_dependency_reference"):
        reconcile = """
 if resp.Identity!=nil && identity.ID!=object.ID.ValueString(){
 identity.ID=object.ID.ValueString()
 resp.Diagnostics.Append(resp.Identity.Set(ctx,identity)...)
 if resp.Diagnostics.HasError(){return}
 }
"""
    read = start("Read") + f""" var object {model}
 var identity sharedmodels.{identity_type(name)}

 {context("Read")}
 tflog.Debug(ctx,fmt.Sprintf("Starting Read method for: %s",ResourceName))

 operation:=constants.TfOperationRead
 if retryOp,ok:=crud.RetryOperation(ctx);ok{{operation=retryOp}}
 ctx=tflog.SetField(ctx,constants.LogFieldInitiatingOperation,operation)

 resp.Diagnostics.Append(req.State.Get(ctx,&object)...)
 if resp.Diagnostics.HasError(){{return}}

 ctx=tflog.SetField(ctx,constants.LogFieldID,object.ID.ValueString())
 tflog.Debug(ctx,fmt.Sprintf("Reading %s with ID: %s",ResourceName,object.ID.ValueString()))

 {timeout("Read","object")}

{extra} identity.ID=object.ID.ValueString()

 if resp.Identity!=nil{{
 resp.Diagnostics.Append(resp.Identity.Set(ctx,identity)...)
 if resp.Diagnostics.HasError(){{return}}
 }}

 remoteResource,err:=r.Refresh(ctx,contract,object.fields())
 if err!=nil{{
 errors.HandleRESTError(ctx,err,resp,operation,r.ReadPermissions)
 return
 }}

 object=MapRemoteStateToTerraform(ctx,object,remoteResource,&resp.Diagnostics)
 if resp.Diagnostics.HasError(){{return}}
{reconcile}
 resp.Diagnostics.Append(resp.State.Set(ctx,&object)...)
 if resp.Diagnostics.HasError(){{return}}

 tflog.Debug(ctx,fmt.Sprintf("Finished Read Method: %s",ResourceName))
}}
"""
    delete = start("Delete") + f""" var object {model}

 {context("Delete")}
 tflog.Debug(ctx,fmt.Sprintf("Starting deletion of resource: %s",ResourceName))

 resp.Diagnostics.Append(req.State.Get(ctx,&object)...)
 if resp.Diagnostics.HasError(){{return}}

 {timeout("Delete","object")}

 resourceID:=object.ID.ValueString()
 ctx=tflog.SetField(ctx,constants.LogFieldID,resourceID)
 tflog.Info(ctx,fmt.Sprintf("Deleting %s with ID: %s",ResourceName,resourceID))

 err:=r.Client.Delete(ctx,contract,object.fields())
 if err!=nil{{
 errors.HandleRESTError(ctx,err,resp,constants.TfOperationDelete,r.WritePermissions[constants.TfOperationDelete])
 return
 }}

 tflog.Debug(ctx,fmt.Sprintf("Deleted %s with ID: %s",ResourceName,resourceID))
 tflog.Debug(ctx,fmt.Sprintf("Removing %s from Terraform state",ResourceName))
 resp.State.RemoveResource(ctx)

 tflog.Debug(ctx,fmt.Sprintf("Finished Delete Method: %s",ResourceName))
}}
"""
    return write("Create") + read + write("Update") + delete
