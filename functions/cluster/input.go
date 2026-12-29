package main

import (
	"github.com/crossplane/function-sdk-go/errors"
	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"github.com/crossplane/function-sdk-go/request"
)

// input is everything a run needs, read once from the request and never changed.
// Nothing observed is in it: every resource is composed from the start and
// depends only on the parameters.
type input struct {
	*parameters

	namespace string // the XR's
}

func newInput(req *fnv1.RunFunctionRequest) (*input, error) {
	oxr, err := request.GetObservedCompositeResource(req)
	if err != nil {
		return nil, errors.Wrap(err, "cannot get observed composite resource")
	}
	p, err := parseParameters(oxr.Resource)
	if err != nil {
		return nil, err
	}
	return &input{parameters: p, namespace: oxr.Resource.GetNamespace()}, nil
}
