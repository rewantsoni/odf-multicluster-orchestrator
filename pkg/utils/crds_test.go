package utils

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	extv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestGetAvailableCRDNames(t *testing.T) {
	scheme := runtime.NewScheme()
	assert.NoError(t, extv1.AddToScheme(scheme))
	c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(
		&extv1.CustomResourceDefinition{ObjectMeta: metav1.ObjectMeta{Name: ClusterVersionCrdName}},
		&extv1.CustomResourceDefinition{ObjectMeta: metav1.ObjectMeta{Name: TLSProfileCrdName}},
	).Build()

	got, err := GetAvailableCRDNames(context.TODO(), c)
	assert.NoError(t, err)
	assert.Equal(t, map[string]bool{ClusterVersionCrdName: true, TLSProfileCrdName: true}, got)
	assert.False(t, got[ConsolePluginCrdName])
}
