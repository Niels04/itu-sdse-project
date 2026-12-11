This guide outlines a step by step process for hosting the project on azure once you have a working docker image on ghcr.io
ANYTHING MARKED WITH `<text>` needs to be replaced by your own text. 

Install az cli tool
MacOs:
```console
brew install azure-cli
```

Linux/WSL:
```console
curl -fsSL 'https://azurecliprod.blob.core.windows.net/$root/deb_install.sh' | sudo bash
```


Login using browser
```console
az login
```

Add extension and register namespaces
```console
az extension add --name containerapp --upgrade
az provider register --namespace Microsoft.App
az provider register --namespace Microsoft.OperationalInsights
```

Create RG in the right region
```console
RG=mlops-itu-rg
ENV=mlops-itu-env
LOC=<location available to your account>

az group create --name $RG --location $LOC
az containerapp env create --name $ENV --resource-group $RG --location $LOC
```

Substitute infra fields with az query output
```console
SUB=$(az account show --query id -o tsv)
OWNER=<your-github-user-lowercase>
TAG=<commit-sha of an image on GHCR>
GHCR_TOKEN=<your ghcr classic token with package read access>

sed \
  -e "s/__TAG__/$TAG/" \
  -e "s/__OWNER__/$OWNER/" \
  -e "s/__SUBSCRIPTION_ID__/$SUB/" \
  -e "s/__RESOURCE_GROUP__/$RG/" \
  -e "s/__ENVIRONMENT__/$ENV/" \
  -e "s/__LOCATION__/$LOC/" \
  -e "s/__GHCR_TOKEN__/$GHCR_TOKEN/" \
  ./infra/azure/app.yaml > /tmp/app.rendered.yaml

az containerapp create \
  --name mlops-itu-jtk \
  --resource-group $RG \
  --yaml /tmp/app.rendered.yaml  
```

View the endpoint url:
```bash
az containerapp show   --name mlops-itu-jtk   --resource-group "$RG"   --query properties.configuration.ingress.fqdn   --output tsv
```

If a new image needs to be pushed here's the update command
```console
NEW_TAG=<your-new-tag>   # e.g. the commit SHA

az containerapp update \
  --name mlops-itu-jtk \
  --resource-group $RG \
  --image ghcr.io/$OWNER/model-serve:$NEW_TAG
```

### Setting up a Federated Credential for Azure (OIDC)

To enable automated deployments from GitHub Actions without storing long-lived Azure credentials, configure OpenID Connect (OIDC) authentication.

**1. Retrieve the GitHub repository identity, set resource group & owner**

```bash
RG=mlops-itu-rg
OWNER=<your-github-user-lowercase>
REPOSITORY=<your repo name>
SUBJECT=$(gh api repos/$OWNER/$REPOSITORY \
  --jq '"repo:\(.owner.login)@\(.owner.id)/\(.name)@\(.id):ref:refs/heads/main"')
```

Defines the GitHub Actions OIDC subject that Azure will trust, restricting authentication to workflows running from the specified repository's `main` branch.

**2. Create an Azure Entra ID application**

```bash
CLIENT_ID=$(az ad app create \
  --display-name "itu-sdse-project-github-actions" \
  --sign-in-audience AzureADMyOrg \
  --query appId -o tsv)
```

Creates an application registration in Azure Entra ID and stores its Application (Client) ID in `CLIENT_ID`.

**3. Create a service principal**

```bash
az ad sp create --id "$CLIENT_ID"
```

Creates a service principal for the application, allowing it to be assigned permissions and authenticate against Azure resources.

**4. Retrieve the service principal object ID**

```bash
SP_OBJECT_ID=$(az ad sp show --id "$CLIENT_ID" --query id -o tsv)
```

Retrieves the service principal's Object ID and stores it in `SP_OBJECT_ID` for the subsequent role assignment.

**5. Create the federated credential configuration**

```bash
cat > github-main-fic.json <<'JSON'
{
  "name": "github-actions-main",
  "issuer": "https://token.actions.githubusercontent.com/",
  "subject": "$SUBJECT",
  "description": "GitHub Actions deployment from main",
  "audiences": ["api://AzureADTokenExchange"]
}
JSON
```

Creates a JSON configuration defining GitHub Actions as the trusted identity provider and restricting authentication to the specified repository and branch.

**6. Register the federated credential in Azure**

```bash
az ad app federated-credential create \
  --id "$CLIENT_ID" \
  --parameters @github-main-fic.json
```

Registers the federated credential with the Azure application, enabling GitHub Actions to exchange its OIDC token for an Azure access token.

**7. Retrieve the resource group ID**

```bash
RESOURCE_GROUP_ID=$(az group show --name "$RG" --query id -o tsv)
```

Retrieves the Azure Resource Manager ID of the resource group where the deployment permissions should be granted.

**8. Assign deployment permissions**

```bash
az role assignment create \
  --assignee-object-id "$SP_OBJECT_ID" \
  --assignee-principal-type ServicePrincipal \
  --role "Container Apps Contributor" \
  --scope "$RESOURCE_GROUP_ID"
```

Grants the service principal the Container Apps Contributor role at resource group level, allowing it to manage Container Apps within that resource group.

**9. Retrieve the Azure tenant ID**

```bash
TENANT_ID=$(az account show --query tenantId -o tsv)
```

Retrieves the Azure tenant ID required by GitHub Actions to authenticate against the correct Azure directory.

**10. Retrieve the Azure subscription ID**
```bash
SUBSCRIPTION_ID=$(az account show --query id -o tsv)
```

**10. Display the authentication details**

```bash
printf 'Client ID: %s\nTenant ID: %s\nSubscription ID: %s\n' \
  "$CLIENT_ID" "$TENANT_ID" "$SUBSCRIPTION_ID"
```

Put these in your github repo's secrets as: "AZURE_CLIENT_ID", "AZURE_TENANT_ID", "AZURE_SUBSCRIPTION_ID"

**11. Verify the federated credential (optional)**

```bash
az ad app federated-credential list --id "$CLIENT_ID" \
  --query '[].{Name:name,Issuer:issuer,Subject:subject,Audiences:audiences}' -o table
```

Lists the application's federated credentials in a readable table to verify that the GitHub Actions identity was registered correctly.