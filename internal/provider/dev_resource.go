package provider

import (
    "context"
    "fmt"
    "time"
    
    "github.com/hashicorp/terraform-plugin-framework/attr"
    "github.com/hashicorp/terraform-plugin-framework/resource"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema"
    "github.com/hashicorp/terraform-plugin-framework/types"

    "terraform-provider-devops/internal/client"
)

// Ensure the implementation satisfies the expected interfaces.
var (
    _ resource.Resource = &devResource{}
    _ resource.ResourceWithConfigure = &devResource{}
)

var engineerAttrTypes = map[string]attr.Type{
    "name": types.StringType,
    "id": types.StringType,
    "email": types.StringType,
}

// NewDevResource is a helper function to simplify the provider implementation.
func NewDevResource() resource.Resource {
    return &devResource{}
}

// devResource is the resource implementation.
type devResource struct{
    client *client.Client
}

type devResourceModel struct {
    Name types.String `tfsdk:"name"`
    ID types.String `tfsdk:"id"`
    //Engineers []engineersModel `tfsdk:"engineers"`
    Engineers types.List `tfsdk:"engineers"`
    LastUpdated types.String     `tfsdk:"last_updated"`
}

// Metadata returns the resource type name.
func (r *devResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_dev"
}

// Schema defines the schema for the resource.
func (r *devResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
    resp.Schema = schema.Schema{
        Attributes: map[string]schema.Attribute{
          "name": schema.StringAttribute{
            Required: true,
          },
          "id": schema.StringAttribute{
            Computed: true,
          },
          "last_updated": schema.StringAttribute{
            Computed: true,
          },
          "engineers": schema.ListNestedAttribute{
            Computed: true,
            NestedObject: schema.NestedAttributeObject{
              Attributes: map[string]schema.Attribute{
                "name": schema.StringAttribute{
                  Computed: true,
                }, 
                "id": schema.StringAttribute{
                  Optional: true,
                },
                "email": schema.StringAttribute{
                  Computed: true,
                },
              },
            },
          },
        },
    }
}

// Create creates the resource and sets the initial Terraform state.
func (r *devResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
    // Retrieve values from plan
    var plan devResourceModel
    diags := req.Plan.Get(ctx, &plan)
    resp.Diagnostics.Append(diags...)
    if resp.Diagnostics.HasError() {
        return
    }

    // Create new dev
    dev, err := r.client.CreateDev(string(plan.Name.ValueString()))
    if err != nil {
        resp.Diagnostics.AddError(
            "Error creating dev",
            "Could not create dev, unexpected error: "+err.Error(),
        )
        return
    }

    // Map response body to schema and populate Computed attribute values
    plan.Name = types.StringValue(dev.Name) // Not sure if this is needed
    plan.ID = types.StringValue(dev.ID)
    plan.Engineers = types.ListValueMust(types.ObjectType{AttrTypes: engineerAttrTypes}, []attr.Value{})
    plan.LastUpdated = types.StringValue(time.Now().Format(time.RFC850))

    // Set state to fully populated data
    diags = resp.State.Set(ctx, plan)
    resp.Diagnostics.Append(diags...)
    if resp.Diagnostics.HasError() {
        return
    }
}

// Read refreshes the Terraform state with the latest data.
func (r *devResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
    // Get current state
    var state devResourceModel
    diags := req.State.Get(ctx, &state)
    resp.Diagnostics.Append(diags...)
    if resp.Diagnostics.HasError() {
        return
    }

    // Get refreshed dev value from HashiCups
    dev, err := r.client.GetDev(state.ID.ValueString())
    if err != nil {
        resp.Diagnostics.AddError(
            "Error Reading HashiCups Dev",
            "Could not read HashiCups dev ID "+state.ID.ValueString()+": "+err.Error(),
        )
        return
    }

    // Overwrite items with refreshed state
    state.Name = types.StringValue(dev.Name)
    state.ID = types.StringValue(dev.ID)
    
    var engineerStates []engineersModel
    for _, engineer := range dev.Engineers {
        engineerStates = append(engineerStates, engineersModel{
            Name: types.StringValue(engineer.Name),
            ID: types.StringValue(engineer.ID),
            Email: types.StringValue(engineer.Email),
        })
      /*engineerState := engineersModel{
        Name:        types.StringValue(engineer.Name),
        ID:          types.StringValue(engineer.ID),
        Email:       types.StringValue(engineer.Email),
      }
      state.Engineers = append(state.Engineers, engineerState)*/
    }
    state.Engineers, diags = types.ListValueFrom(ctx, types.ObjectType{AttrTypes: engineerAttrTypes}, engineerStates)
    resp.Diagnostics.Append(diags...)
    if resp.Diagnostics.HasError() {
        return
    }

    // Set refreshed state
    diags = resp.State.Set(ctx, &state)
    resp.Diagnostics.Append(diags...)
    if resp.Diagnostics.HasError() {
        return
    }

}

// Update updates the resource and sets the updated Terraform state on success.
func (r *devResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
    // Retrieve values from plan
    /*var plan devResourceModel
    diags := req.Plan.Get(ctx, &plan)
    resp.Diagnostics.Append(diags...)
    if resp.Diagnostics.HasError() {
        return
    }

    // Generate API request body from plan
    var devopsItems []devops.DevItem
    for _, item := range plan.Items {
        devopsItems = append(devopsItems, devops.DevItem{
            Coffee: devops.Coffee{
                ID: int(item.Coffee.ID.ValueInt64()),
            },
            Quantity: int(item.Quantity.ValueInt64()),
        })
    }

    // Update existing dev
    _, err := r.client.UpdateDev(plan.ID.ValueString(), devopsItems)
    if err != nil {
        resp.Diagnostics.AddError(
            "Error Updating HashiCups Dev",
            "Could not update dev, unexpected error: "+err.Error(),
        )
        return
    }

    // Fetch updated items from GetDev as UpdateDev items are not
    // populated.
    dev, err := r.client.GetDev(plan.ID.ValueString())
    if err != nil {
        resp.Diagnostics.AddError(
            "Error Reading HashiCups Dev",
            "Could not read HashiCups dev ID "+plan.ID.ValueString()+": "+err.Error(),
        )
        return
    }

    // Update resource state with updated items and timestamp
    plan.Items = []devItemModel{}
    for _, item := range dev.Items {
        plan.Items = append(plan.Items, devItemModel{
            Coffee: devItemCoffeeModel{
                ID:          types.Int64Value(int64(item.Coffee.ID)),
                Name:        types.StringValue(item.Coffee.Name),
                Teaser:      types.StringValue(item.Coffee.Teaser),
                Description: types.StringValue(item.Coffee.Description),
                Price:       types.Float64Value(item.Coffee.Price),
                Image:       types.StringValue(item.Coffee.Image),
            },
            Quantity: types.Int64Value(int64(item.Quantity)),
        })
    }
    plan.LastUpdated = types.StringValue(time.Now().Format(time.RFC850))

    diags = resp.State.Set(ctx, plan)
    resp.Diagnostics.Append(diags...)
    if resp.Diagnostics.HasError() {
        return
    }*/
}

// Delete deletes the resource and removes the Terraform state on success.
func (r *devResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
}

// Configure adds the provider configured client to the resource.
func (r *devResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
    // Add a nil check when handling ProviderData because Terraform
    // sets that data after it calls the ConfigureProvider RPC.
    if req.ProviderData == nil {
        return
    }

    client, ok := req.ProviderData.(*client.Client)

    if !ok {
        resp.Diagnostics.AddError(
            "Unexpected Data Source Configure Type",
            fmt.Sprintf("Expected *devops.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
        )

        return
    }

    r.client = client
}
