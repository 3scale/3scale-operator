package controllers

import (
	"testing"

	capabilitiesv1beta1 "github.com/3scale/3scale-operator/apis/capabilities/v1beta1"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// readOpenAPISecret must only ever look up the OAS source secret in the
// ActiveDoc CR's own namespace, regardless of what SecretRef.Namespace says.
func TestActiveDocThreescaleReconciler_readOpenAPISecret(t *testing.T) {
	const (
		crNamespace     = "testNamespace"
		secretNamespace = "otherNamespace"
		secretName      = "testActiveDocSecret"
	)

	oasData := `
openapi: "3.0.0"
info:
  version: 1.0.0
  title: Swagger Petstore
  license:
    name: MIT
servers:
  - url: http://petstore.swagger.io/v1
paths:
  /pets:
    get:
      summary: List all pets
      operationId: listPets
      responses:
        '200':
          description: A paged array of pets
`
	validSecret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: secretName, Namespace: crNamespace},
		Data:       map[string][]byte{"oas": []byte(oasData)},
	}

	tests := []struct {
		name    string
		secret  *corev1.Secret
		wantErr bool
	}{
		{
			name:   "secret in the ActiveDoc CR's own namespace is read",
			secret: validSecret,
		},
		{
			name: "secretRef.Namespace is ignored, secret in that namespace is not found",
			secret: &corev1.Secret{
				ObjectMeta: metav1.ObjectMeta{Name: secretName, Namespace: secretNamespace},
				Data:       validSecret.Data,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			activeDocCR := &capabilitiesv1beta1.ActiveDoc{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "testCR",
					Namespace: crNamespace,
				},
				Spec: capabilitiesv1beta1.ActiveDocSpec{
					ActiveDocOpenAPIRef: capabilitiesv1beta1.ActiveDocOpenAPIRefSpec{
						SecretRef: &corev1.ObjectReference{
							Name:      secretName,
							Namespace: secretNamespace,
						},
					},
				},
			}

			r := &ActiveDocThreescaleReconciler{
				BaseReconciler: getOpenAPIBaseReconciler(tt.secret, activeDocCR),
				resource:       activeDocCR,
			}

			_, err := r.readOpenAPISecret()
			if (err != nil) != tt.wantErr {
				t.Fatalf("readOpenAPISecret() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
