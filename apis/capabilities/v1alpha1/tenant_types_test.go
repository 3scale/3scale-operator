package v1alpha1

import (
	"testing"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// secretRefs with a Namespace set to a different namespace than the Tenant
// must never be honored: secret lookups must always be confined to the
// Tenant's own namespace.
func testTenant() *Tenant {
	return &Tenant{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "mytenant",
			Namespace: "tenantNs",
		},
		Spec: TenantSpec{
			TenantSecretRef: v1.SecretReference{
				Name:      "tenant-secret",
				Namespace: "otherNs",
			},
			PasswordCredentialsRef: v1.SecretReference{
				Name:      "password-secret",
				Namespace: "otherNs",
			},
			MasterCredentialsRef: v1.SecretReference{
				Name:      "master-secret",
				Namespace: "otherNs",
			},
		},
	}
}

func TestTenant_MasterSecretKey(t *testing.T) {
	tenant := testTenant()
	want := client.ObjectKey{Name: "master-secret", Namespace: "tenantNs"}
	if got := tenant.MasterSecretKey(); got != want {
		t.Errorf("MasterSecretKey() = %v, want %v", got, want)
	}
}

func TestTenant_AdminPassSecretKey(t *testing.T) {
	tenant := testTenant()
	want := client.ObjectKey{Name: "password-secret", Namespace: "tenantNs"}
	if got := tenant.AdminPassSecretKey(); got != want {
		t.Errorf("AdminPassSecretKey() = %v, want %v", got, want)
	}
}

func TestTenant_TenantSecretKey(t *testing.T) {
	tenant := testTenant()
	want := client.ObjectKey{Name: "tenant-secret", Namespace: "tenantNs"}
	if got := tenant.TenantSecretKey(); got != want {
		t.Errorf("TenantSecretKey() = %v, want %v", got, want)
	}
}
