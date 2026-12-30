"""Emit explicit model field conversions and Framework lifecycle orchestration."""

import resource_crud


def emit(folder, header, title, cls, kind, schema, fw, mod, docs, replacement_only):
    resource = kind == "resource"
    model = cls + "Model"
    fields = {}
    attrs = schema.get("attributes", {})
    for key, definition in attrs.items():
        typ = definition["type"]
        fields[key] = (typ if isinstance(typ, str) else typ[0]).title()
    for key, definition in schema.get("blockTypes", {}).items():
        mode = definition["nestingMode"]
        fields[key] = "Object" if mode == "single" else mode.title()

    def file(imports):
        return (header + "package restV1" + title + "\n\nimport (\n" +
                "".join(f'"{path}"\n' for path in [*imports,mod+"/constants"]) + ")\n\n")

    convert = mod + "/services/common/convert"
    logging = mod + "/services/common/logging"
    subject = "resource" if resource else "data source"
    log_kind = "constants.LogKindResource" if resource else "constants.LogKindDataSource"
    state = file(["context", fw+"/diag", convert, logging])
    state += f"""// MapRemoteStateToTerraform maps the remote {folder.name.replace('_', ' ')} {subject} to Terraform state.
func MapRemoteStateToTerraform(ctx context.Context, data {model}, remote map[string]any, """
    state += f"""d *diag.Diagnostics) {model} {{
    if remote==nil{{logging.SkipState(ctx,{log_kind},contract.Type);return data}}
    log:=logging.Start(ctx,{log_kind},contract.Type,constants.LogActionMapState)
    defer log.Finish(d)
    mapper:=convert.State{{Context:ctx,Remote:remote,Diagnostics:d"""
    if resource:
        state += ",Refresh:true"
    state += "}\n"
    inputs = f"// fields converts the {model} to the field values used by the REST client.\nfunc (data *{model}) fields() map[string]any {{\nreturn map[string]any{{\n"
    secrets = []
    for key, typ in fields.items():
        member = "ID" if resource and key == "id" else "".join(w.title() for w in key.split("_"))
        if resource and key == "timeouts":
            # Provider-local configuration survives refresh and never enters REST payloads.
            continue
        if resource and key.endswith("_wo"):
            secrets.append((key, member))
            continue
        inputs += f'"{key}":convert.FrameworkToREST{typ}(data.{member}),\n'
        assignment = f'data.{member}=mapper.RESTToFramework{typ}("{key}",data.{member})\n'
        state += assignment
    state += "log.Target(data." + ("ID" if resource else "Id") + ")\nreturn data\n}\n"
    inputs += "}\n}\n"
    (folder/"state.go").write_text(state)

    if not resource:
        return inputs + f"""
{docs["Read"]}func(s *{cls}) Read(ctx context.Context,q f.ReadRequest,r *f.ReadResponse){{
 log:=logging.Start(ctx,constants.LogKindDataSource,contract.Type,constants.TfOperationRead)
 defer log.Finish(&r.Diagnostics)
 var data {model}
 r.Diagnostics.Append(q.Config.Get(ctx,&data)...)
 if r.Diagnostics.HasError(){{return}}
 remote,err:=s.Lookup(ctx,contract,data.fields())
 if err!=nil{{r.Diagnostics.AddError("Cannot read "+constants.ProviderTypePrefix+contract.Type,err.Error());return}}
 data=MapRemoteStateToTerraform(ctx,data,remote,&r.Diagnostics)
 log.Target(data.Id)
 if !r.Diagnostics.HasError(){{r.Diagnostics.Append(r.State.Set(ctx,&data)...)}}
}}
"""
    construct = file(["context", "fmt", "github.com/hashicorp/terraform-plugin-log/tflog", mod+"/services/common/constructors", fw+"/diag", fw+"/tfsdk", convert, logging, mod+"/services/common/crud"])
    construct += inputs + f"""
// constructResource converts the {model} into an Infraweave REST request.
// A prior model selects the update operation and supplies the existing identity.
func(s *{cls}) constructResource(ctx context.Context,data,prior *{model},config tfsdk.Config,d *diag.Diagnostics)*crud.Request{{
 log:=logging.Start(ctx,constants.LogKindResource,contract.Type,constants.LogActionConstruct)
 defer log.Finish(d)
 if prior!=nil{{log.Target(prior.ID)}}
 fields:=data.fields()
 var old map[string]any
 if prior!=nil{{old=prior.fields()}}
"""
    if secrets:
        construct += f"""
 // Write-only fields are absent from the plan and must never enter state.
 if config.Raw.Type()!=nil{{
 var configured {model}
 d.Append(config.Get(ctx,&configured)...)
 if d.HasError(){{return nil}}
"""
        for key, member in secrets:
            construct += f"""
 if value:=convert.FrameworkToRESTString(configured.{member});value!=nil{{
 if fields["{key[:-3]}"]!=nil{{d.AddError("Conflicting values","Set only one of {key} and {key[:-3]}.");return nil}}
 fields["{key}"]=value
 }}
"""
        construct += "}\n"
    construct += """
 request:=s.Construct(ctx,contract,fields,old,d)
 if d.HasError()||request==nil{return nil}
 if requestBody:=request.Body();requestBody!=nil{
 if err:=constructors.DebugLogRESTObject(log.Context(),fmt.Sprintf("Final JSON to be sent to Infraweave REST API for resource %s", constants.ProviderTypePrefix+contract.Type),requestBody);err!=nil{
 tflog.Error(log.Context(),"Failed to debug log object",map[string]any{constants.LogFieldError:err.Error()})
 }
 }
 return request
}
"""
    (folder/"construct.go").write_text(construct)

    return resource_crud.emit(folder.name, cls, schema, docs, replacement_only)
