"""Generate list services and their matching managed resource identity schemas."""

PARENTS = "stack_id module_id"
SUBJECTS = "user_id api_key_id stack_id idp_group_mapping_id flows_project_id"
# A tuple is (required identity fields, alternative parent fields, list scope).
SCOPES = {
    "context_attachment": ("context_id", PARENTS, "context_id"),
    "policy_attachment": ("policy_id", PARENTS, PARENTS),
    "azure_integration_consent": ("integration_id", "", ""),
    "environment_variable": ("name", PARENTS+" context_id", PARENTS+" context_id"),
    "mounted_file": ("relative_path", PARENTS+" context_id", PARENTS+" context_id"),
    "named_webhook_secret_header": ("webhook_id key", "", "webhook_id"),
    "repo_file": ("repo_id path", "", "repo_id"),
    "role_attachment": ("", SUBJECTS, SUBJECTS),
    "stack_dependency": ("stack_id depends_on_stack_id", "", "stack_id"),
    "stack_dependency_reference": ("stack_dependency_id input_name", "", "stack_id"),
    "worker_pool_recycle": ("worker_pool_id", "", ""),
    "version": ("module_id", "", "module_id"),
    "template_version": ("template_id", "", "template_id"),
    "template_deployment": ("template_id", "", ""),
}
for name in ("run","task"):
    SCOPES[name] = ("stack_id","","stack_id")
for name in ("stack_activator","stack_destructor","drift_detection"):
    SCOPES[name] = ("stack_id","","")
for name in ("aws_role","stack_aws_role","gcp_service_account","stack_gcp_service_account"):
    SCOPES[name] = ("",PARENTS,"")
SCOPES["webhook"] = ("",PARENTS,PARENTS)
for name in ("aws_integration_attachment","azure_integration_attachment"):
    SCOPES[name] = ("integration_id",PARENTS,"integration_id")
for name in ("scheduled_run","scheduled_task","scheduled_delete_stack"):
    SCOPES[name] = ("stack_id schedule_id","","stack_id")


def identity_key(key):
    """Name the shared Go attribute constant for an identity or scope key."""
    initialisms = {"api":"API", "id":"ID", "idp":"IDP"}
    return "constants.Attr" + "".join(initialisms.get(part,part.title()) for part in key.split("_"))


def identity(name, title):
    required, optional, _ = SCOPES.get(name, ("","",""))
    attrs = "".join(f'{identity_key(key)}:identityschema.StringAttribute{{RequiredForImport:true}},\n'
                    for key in ["id", *required.split()])
    attrs += "".join(f'{identity_key(key)}:identityschema.StringAttribute{{OptionalForImport:true}},\n'
                     for key in optional.split())
    return f"""
// IdentitySchema defines the identity used by list queries and identity imports.
func (s *{title}Resource) IdentitySchema(_ context.Context,_ f.IdentitySchemaRequest,r *f.IdentitySchemaResponse){{
 r.IdentitySchema=identityschema.Schema{{Attributes:map[string]identityschema.Attribute{{
 {attrs}
 }}}}
}}
"""


def sources(name, read_path, scope):
    """Resolve discovery routes from the served and reference OpenAPI contracts."""
    collection = read_path.split("/{")[0]
    if name in ("audit_trail_webhook", "default_runner_image", "security_email"):
        return [(collection, "single", "")]
    if name in ("blueprint", "named_webhook", "template"):
        return [(collection+"/search", "search", "")]
    if name == "template_deployment":
        return [("/template-deployments/search", "search", "")]
    if name in ("gitlab_integration","azure_devops_integration","bitbucket_datacenter_integration"):
        return [("/vcs-integrations", "collection", "")]
    if name in ("aws_role","stack_aws_role","gcp_service_account","stack_gcp_service_account"):
        return [("/stacks","collection","stack_id"),("/modules","collection","module_id")]
    if not scope:
        return [(collection, "collection", "")]
    if name == "role_attachment":
        return [
            ("/managed-users/{parent}/user-role-bindings","collection","user_id"),
            ("/api-keys/{parent}/api-key-role-bindings","collection","api_key_id"),
            ("/managed-user-groups/{parent}/user-role-bindings","collection","idp_group_mapping_id"),
            ("/stacks/{parent}/role-bindings","collection","stack_id"),
            ("/flows-projects","collection","flows_project_id"),
        ]
    if name == "run":
        return [("/stacks/{parent}/runs","collection","stack_id"),
                ("/stacks/{parent}/proposed-runs","collection","stack_id")]
    suffix, mode = {
        "task": ("/tasks","collection"),
        "template_version": ("/search-template-versions","query"),
        "version": ("/versions","collection"),
        "repo_file": ("/files/search","files"),
    }.get(name, ("","embedded"))
    roots = {"stack_id":"/stacks","module_id":"/modules","context_id":"/contexts",
             "repo_id":"/repos","webhook_id":"/named-webhooks-integrations",
             "template_id":"/templates","integration_id":collection}
    return [(roots[key]+"/{parent}"+suffix, mode, key) for key in scope]


def emit(internal, folder, name, title, header, mod, fw, read_path):
    target = internal/'services/list-resources'/folder.relative_to(internal/'services/resources')
    target.mkdir(parents=True,exist_ok=True)
    common = mod+"/services/common/crud"
    managed = mod+"/"+str(folder.relative_to(internal))
    cls = title+"ListResource"
    model = title+"ListConfigModel"
    scope = SCOPES.get(name, ("","",""))[2].split()
    routes = sources(name,read_path,scope)
    specs = ""
    for path, mode, key in routes:
        parent = f", Parent:{identity_key(key)}" if key else ""
        specs += f'{{Path:"{path}", Mode:constants.ListMode{mode.title()}{parent}}},\n'
    keys = ["id","name",*scope]
    def member(k):
        return "".join(part.title() for part in k.split("_"))
    def write(file, imports, body):
        text=header+f"package restV1{title}\n\nimport (\n"
        for path in imports:
            text+=path+'\n' if '"' in path else f'"{path}"\n'
        (target/file).write_text(text+")\n\n"+body)
    attrs="".join(f'{member(k)} types.String `tfsdk:"{k}"`\n' for k in keys)
    write("model.go",[fw+"/types"],f"// {model} contains the query filters.\ntype {model} struct {{\n{attrs}}}\n")
    schema=""
    for k in keys:
        flag="Required" if scope==[k] else "Optional"
        desc="Exact match for "+k+"." if k not in scope else ("Select exactly one parent." if len(scope)>1 else "Parent identifier.")
        schema+=f'"{k}":schema.StringAttribute{{{flag}:true,MarkdownDescription:"{desc}"}},\n'
    write("list_resource.go",["context",fw+"/list",fw+"/list/schema",fw+"/resource",common,mod+"/constants"],f"""
var _ list.ListResourceWithConfigure = &{cls}{{}}

// New{cls} returns a list resource for infraweave_{name}.
func New{cls}() list.ListResource {{return &{cls}{{}}}}

type {cls} struct {{crud.Client}}

// Metadata matches the managed resource type name.
func(s *{cls}) Metadata(_ context.Context,q resource.MetadataRequest,r *resource.MetadataResponse){{r.TypeName=q.ProviderTypeName+"_"+constants.Service{title}}}

// Configure binds the shared Infraweave REST client.
func(s *{cls}) Configure(_ context.Context,q resource.ConfigureRequest,r *resource.ConfigureResponse){{s.Bind(q.ProviderData,&r.Diagnostics)}}

// ListResourceConfigSchema defines filters for infraweave_{name}.
func(s *{cls}) ListResourceConfigSchema(_ context.Context,_ list.ListResourceSchemaRequest,r *list.ListResourceSchemaResponse){{
 r.Schema=schema.Schema{{Attributes:map[string]schema.Attribute{{
 {schema}
 }}}}
}}
""")
    parents="".join(f'{identity_key(k)}:data.{member(k)}.ValueString(),\n' for k in scope)
    write("list_filters.go",[common,mod+"/constants"] if scope else [common],f"""
// buildFilters selects the parent scope and exact ID and name filters.
func buildFilters(data {model}) crud.ListFilters {{
 return crud.ListFilters{{ID:data.Id.ValueString(),Name:data.Name.ValueString(),Parents:map[string]string{{
 {parents}
 }}}}
}}
""")
    write("list_pagination.go",["context",common,mod+"/constants"],f"""
// listAllResourcesWithPageIterator follows Infraweave collection and search cursors.
func(s *{cls}) listAllResourcesWithPageIterator(ctx context.Context,filters crud.ListFilters,limit int64)([]crud.ListItem,error){{
 return s.ListItems(ctx,constants.Service{title},filters,limit,[]crud.ListSource{{
 {specs}
 }})
}}
""")
    write("list.go",["context",fw+"/list",common,mod+"/constants",f'managed "{managed}"',"github.com/hashicorp/terraform-plugin-log/tflog"],f"""
// List discovers infraweave_{name} instances and streams their Terraform identities.
func(s *{cls}) List(ctx context.Context,q list.ListRequest,stream *list.ListResultsStream){{
 var data {model}
 d:=q.Config.Get(ctx,&data)
 if d.HasError(){{stream.Results=list.ListResultsStreamDiagnostics(d);return}}
 items,err:=s.listAllResourcesWithPageIterator(ctx,buildFilters(data),q.Limit)
 if err!=nil{{d.AddError("Error listing "+constants.ProviderTypePrefix+constants.Service{title},err.Error());stream.Results=list.ListResultsStreamDiagnostics(d);return}}
 tflog.Debug(ctx,"Listed "+constants.ProviderTypePrefix+constants.Service{title},map[string]any{{constants.LogFieldOperation:constants.TfOperationList,"count":len(items)}})
 stream.Results=s.streamResults(ctx,q,items)
}}

// streamResults uses the managed Read method when the query requests resource state.
func(s *{cls}) streamResults(ctx context.Context,q list.ListRequest,items []crud.ListItem)func(func(list.ListResult)bool){{
 return s.StreamResults(ctx,q,items,managed.New{title}Resource)
}}
""")
    return mod+"/"+str(target.relative_to(internal))
