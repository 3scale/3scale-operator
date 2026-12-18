# Tenant CRD reference

## Table of Contents

* [Tenant](#tenant)
  * [TenantSpec](#tenantspec)
  * [Master Secret](#master-secret)
    * [Admin Secret](#admin-secret)
    * [Tenant Secret](#tenant-secret)
  * [TenantStatus](#tenantstatus)

Generated using [github-markdown-toc](https://github.com/ekalinin/github-markdown-toc)

## Tenant

| **Field** | **json field**| **Type** | **Info** |
| --- | --- | --- | --- |
| Spec | `spec` | [TenantSpec](#TenantSpec) | The specfication for Tenant custom resource |
| Status | `status` | [TenantStatus](#TenantStatus) | The status for the Tenant custom resource |

### TenantSpec

| **Field** | **json field**| **Type** | **Info** | **Required** |
| --- | --- | --- | --- | -- |
| Organization Name | `organizationName` | string | Organization Name | Yes |
| Email | `email` | string | Admin email address | Yes |
| Admin Username | `username` | string | Admin credentials: username | Yes |
| Master Account Domain URL | `systemMasterUrl` | string | Master Account URL | Yes |
| Master Account Credentials Secret | `masterCredentialsRef` | object | See [Master Secret](#Master-Secret) for more details | Yes |
| Admin Secret | `passwordCredentialsRef` | object | See [Admin Secret](#Admin-Secret) for more details | Yes |
| Tenant Credentials Secret | `tenantSecretRef` | object | See [Tenant Secret](#Tenant-Secret) for more details | No |
| Finance Support Email             | `financeSupportEmail` | string | Finance support email address            | No |
| From Email                        | `fromEmail` | string | From email address                                 | No |
| Support Email                     | `supportEmail` | string | Support email address                           | No |
| Site Access Code                  | `siteAccessCode` | string | Site access code                              | No |

#### Master Secret
Tenants can be managed using master provider account credentials. This secret provides those credentials to the 3scale operator.

**Note**: The secret referenced by `masterCredentialsRef` is always looked up in the Tenant CR's own namespace. If a `namespace` field is set on the reference, it is ignored.

The credentials are tipically provided by [APIManager](operator-user-guide.md#Basic-installation)
and stored in the secret name [system-seed](apimanager-reference.md#system-seed).
If this is the case, `masterCredentialsRef` object should look like:

```yaml
masterCredentialsRef:
  name: system-seed
```

Tenant controller will fetch the secret and read the following fields:

| **Field** | **Description** |
| --- | --- |
| *MASTER_ACCESS_TOKEN* | Master provider account access token with *Account Management API* scope and *Read & Write* permission|

If secret needs to be created manually, can be defined in the following way:

```sh
$ cat ecorp-master-secret.yaml
apiVersion: v1
kind: Secret
metadata:
  name: ecorp-master-secret
type: Opaque
stringData:
  MASTER_ACCESS_TOKEN: <master access token>

$ oc create -f ecorp-master-secret.yaml
secret/ecorp-master-secret created
```

then, `masterCredentialsRef` object should look like:

```yaml
masterCredentialsRef:
  name: ecorp-master-secret
```

#### Admin Secret

Tenant creation requires Admin username, email and password. The password will be provided as a secret and referenced by `passwordCredentialsRef` object.

*IMPORTANT* This *Admin Secret* has to be created *before* **Tenant custom resource** is created. Otherwise, **3scale operator** will complain.

**Note**: The secret referenced by `passwordCredentialsRef` is always looked up in the Tenant CR's own namespace. If a `namespace` field is set on the reference, it is ignored.

Secret required fields:

| **Field** | **Description** |
| --- | --- |
| *admin_password* | Tenant admin user password value |

Admin secret needs to be created manually, can be defined in the following way:

```sh
$ cat ecorp-admin-secret.yaml
apiVersion: v1
kind: Secret
metadata:
  name: ecorp-admin-secret
type: Opaque
stringData:
  admin_password: <admin password value>


$ oc create -f ecorp-admin-secret.yaml
secret/ecorp-admin-secret created
```

then, `passwordCredentialsRef` object should look like:

```yaml
passwordCredentialsRef:
  name: ecorp-admin-secret
```

#### Tenant Secret
When tenant has been created, tenant level credentials will be created to operate on that particular tenant.
Those credentials will be stored by **tenant controller** in a secret.
`tenantSecretRef` in tenant's spec will reference this specific secret.

**Note**: The secret referenced by `tenantSecretRef` is always looked up in the Tenant CR's own namespace. If a `namespace` field is set on the reference, it is ignored.

Fields available in the tenant secret:

| **Field** | **Description** |
| --- | --- |
| *token* | Tenant's provider key |
| *adminURL* | Tenant's admin domain URL |

**Example Secret:**
```
apiVersion: v1
kind: Secret
metadata:
  name: tenant-secret
type: Opaque
stringData:
  adminURL: https://my3scale-admin.3scale.net:443
  token: "XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX"
```

### TenantStatus

| **Field** | **json field**| **Type** | **Info** |
| --- | --- | --- | --- |
| Admin User ID | `adminID` | string | Internal ID for the admin user |
| Tenant ID | `tenantID` | string | Internal ID for the provider account |
| Tenant Admin Domain URL | `adminURL` | string | Tenant's admin domain URL |

