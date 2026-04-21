package provider

import (
    "context"
    "fmt"

    "github.com/hashicorp/terraform-plugin-framework/datasource"
    "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
    "github.com/hashicorp/terraform-plugin-framework/types"

    "terraform-provider-devops/internal/client"
)

var (
  _ datasource.DataSource = &engineersDataSource{}
  _ datasource.DataSourceWithConfigure = &engineersDataSource{}
)

func NewEngineersDataSource() datasource.DataSource {
    return &engineersDataSource{}
}

type engineersDataSource struct{
    client *client.Client
}

// engineersDataSourceModel maps the data source schema data.
type engineersDataSourceModel struct {
    Engineers []engineersModel `tfsdk:"engineers"`
}

// engineersModel maps engineers schema data.
type engineersModel struct {
    Name        types.String              `tfsdk:"name"`
    ID          types.String              `tfsdk:"id"`
    Email       types.String              `tfsdk:"email"`
}

// engineersIngredientsModel maps engineer ingredients data
type engineersIngredientsModel struct {
    ID types.String `tfsdk:"id"`
}

func (d *engineersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_engineers"
}

func (d *engineersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
    var state engineersDataSourceModel

    engineers, err := d.client.GetEngineers()
    if err != nil {
      resp.Diagnostics.AddError(
        "Unable to Read HashiCups Engineers",
        err.Error(),
      )
      return
    }

    // Map response body to model
    for _, engineer := range engineers {
      engineerState := engineersModel{
        Name:        types.StringValue(engineer.Name),
        ID:          types.StringValue(engineer.ID),
        Email:       types.StringValue(engineer.Email),
      }
      state.Engineers = append(state.Engineers, engineerState)
    }


    // Set state
    diags := resp.State.Set(ctx, &state)
    resp.Diagnostics.Append(diags...)
    if resp.Diagnostics.HasError() {
      return
    }
}


// Configure adds the provider configured client to the data source.
func (d *engineersDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

  d.client = client
}

// Schema defines the schema for the data source.
func (d *engineersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
  resp.Schema = schema.Schema{
    Attributes: map[string]schema.Attribute{
      "engineers": schema.ListNestedAttribute{
        Computed: true,
        NestedObject: schema.NestedAttributeObject{
          Attributes: map[string]schema.Attribute{
            "name": schema.StringAttribute{
              Computed: true,
            },
            "id": schema.StringAttribute{
              Computed: true,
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
