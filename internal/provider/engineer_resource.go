package provider

import (
    "context"
    "fmt"
    "time"

    "github.com/hashicorp/terraform-plugin-framework/path"
    "github.com/hashicorp/terraform-plugin-framework/resource"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema"
    //"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
    //"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
    "github.com/hashicorp/terraform-plugin-framework/types"

    "terraform-provider-devops/internal/client"
)

// Ensure the implementation satisfies the expected interfaces.
var (
    _ resource.Resource = &engineerResource{}
    _ resource.ResourceWithConfigure = &engineerResource{}
    _ resource.ResourceWithImportState = &engineerResource{}
)

// NewEngineerResource is a helper function to simplify the provider implementation.
func NewEngineerResource() resource.Resource {
    return &engineerResource{}
}

// engineerResourceModel maps the resource schema data.
type engineerResourceModel struct {
    Name        types.String     `tfsdk:"name"`
    ID          types.String     `tfsdk:"id"`
    Email       types.String     `tfsdk:"email"`
    LastUpdated types.String     `tfsdk:"last_updated"`
}

// engineerResource is the resource implementation.
type engineerResource struct {
    client *client.Client
}

// Metadata returns the resource type name.
func (r *engineerResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_engineer"
}

// Schema defines the schema for the resource.
func (r *engineerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
    resp.Schema = schema.Schema{
        Attributes: map[string]schema.Attribute{
            "name": schema.StringAttribute{
                Required: true,
            },
            "id": schema.StringAttribute{
                Computed: true,
            },
            "email": schema.StringAttribute{
                Required: true,
            },
            "last_updated": schema.StringAttribute{
                Computed: true,
            },
        },
    }
}

// Create creates the resource and sets the initial Terraform state.
func (r *engineerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
    // Retrieve values from plan
    var plan engineerResourceModel
    diags := req.Plan.Get(ctx, &plan)
    resp.Diagnostics.Append(diags...)
    if resp.Diagnostics.HasError() {
        return
    }

    // Create new engineer
    engineer, err := r.client.CreateEngineer(string(plan.Name.ValueString()), string(plan.Email.ValueString()))
    if err != nil {
        resp.Diagnostics.AddError(
            "Error creating engineer",
            "Could not create engineer, unexpected error: "+err.Error(),
        )
        return
    }
    
    // Map response body to schema and populate Computed attribute values
    plan.Name = types.StringValue(engineer.Name)
    plan.ID = types.StringValue(engineer.ID)
    plan.Email = types.StringValue(engineer.Email)
    plan.LastUpdated = types.StringValue(time.Now().Format(time.RFC850))

    // Set state to fully populated data
    diags = resp.State.Set(ctx, plan)
    resp.Diagnostics.Append(diags...)
    if resp.Diagnostics.HasError() {
        return
    }

}

// Read refreshes the Terraform state with the latest data.
func (r *engineerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
    var state engineerResourceModel
    diags := req.State.Get(ctx, &state)
    resp.Diagnostics.Append(diags...)
    if resp.Diagnostics.HasError() {
        return
    }

    // Get refreshed engineer value from DevOps
    engineer, err := r.client.GetEngineer(state.ID.ValueString())
    if err != nil {
        resp.Diagnostics.AddError(
            "Error Reading DevOps Engineer",
            "Could not read DevOps engineer ID "+state.ID.ValueString()+": "+err.Error(),
        )
        return
    }

    // Overwrite items with refreshed state
    state.Name = types.StringValue(engineer.Name)
    state.ID = types.StringValue(engineer.ID)
    state.Email = types.StringValue(engineer.Email)

    // Set refreshed state
    diags = resp.State.Set(ctx, &state)
    resp.Diagnostics.Append(diags...)
    if resp.Diagnostics.HasError() {
        return
    }
}

// Update updates the resource and sets the updated Terraform state on success.
func (r *engineerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
    // Retrieve Name and Email from plan
    var plan engineerResourceModel
    diags := req.Plan.Get(ctx, &plan)
    resp.Diagnostics.Append(diags...)
    if resp.Diagnostics.HasError() {
        return
    }
    
    // Retrieve ID from state
    var state engineerResourceModel
    diags = req.State.Get(ctx, &state)
    resp.Diagnostics.Append(diags...)
    if resp.Diagnostics.HasError() {
        return
    }

    // Update existing engineer
    _, err := r.client.UpdateEngineer(plan.Name.ValueString(), plan.Email.ValueString(), state.ID.ValueString())
    if err != nil {
        resp.Diagnostics.AddError(
            "Error Updating DevOps Engineer",
            "Could not update engineer, unexpected error: "+err.Error(),
        )
        return
    }

    // Fetch updated items from GetEngineer as UpdateEngineer items are not
    // populated.
    engineer, err := r.client.GetEngineer(state.ID.ValueString())
    if err != nil {
        resp.Diagnostics.AddError(
            "Error Reading HashiCups Engineer",
            "Could not read HashiCups engineer ID "+state.ID.ValueString()+": "+err.Error(),
        )
        return
    }

    plan.ID = state.ID
    plan.Name = types.StringValue(engineer.Name)
    plan.Email = types.StringValue(engineer.Email)
    plan.LastUpdated = types.StringValue(time.Now().Format(time.RFC850))

    diags = resp.State.Set(ctx, plan)
    resp.Diagnostics.Append(diags...)
    if resp.Diagnostics.HasError() {
        return
    }
}

// Delete deletes the resource and removes the Terraform state on success.
func (r *engineerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
    var state engineerResourceModel
    diags := req.State.Get(ctx, &state)
    resp.Diagnostics.Append(diags...)
    if resp.Diagnostics.HasError() {
        return
    }

    // Delete existing engineer
    err := r.client.DeleteEngineer(state.ID.ValueString())
    if err != nil {
        resp.Diagnostics.AddError(
            "Error Deleting HashiCups Engineer",
            "Could not delete engineer, unexpected error: "+err.Error(),
        )
        return
    }

}

// Configure adds the provider configured client to the resource.
func (r *engineerResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
    // Add a nil check when handling ProviderData because Terraform
    // sets that data after it calls the ConfigureProvider RPC.
    if req.ProviderData == nil {
        return
    }

    client, ok := req.ProviderData.(*client.Client)

    if !ok {
        resp.Diagnostics.AddError(
            "Unexpected Data Source Configure Type",
            fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
        )

        return
    }

    r.client = client
}

func (r *engineerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
    // Retrieve import ID and save to id attribute
    resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

