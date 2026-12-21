package main

import (
	"github.com/cert-manager/cert-manager/pkg/acme/webhook/apis/acme/v1alpha1"
	"k8s.io/client-go/rest"
	"k8s.io/klog/v2"
)

type nativeTxtSolver struct{}

func (s *nativeTxtSolver) Name() string { return "native-txt" }

func (s *nativeTxtSolver) Present(ch *v1alpha1.ChallengeRequest) error {
	klog.V(2).Infof("native-txt: present requested for %q", ch.ResolvedFQDN)
	return nil
}

func (s *nativeTxtSolver) CleanUp(ch *v1alpha1.ChallengeRequest) error {
	klog.V(2).Infof("native-txt: cleanup requested for %q", ch.ResolvedFQDN)
	return nil
}

func (s *nativeTxtSolver) Initialize(kubeClientConfig *rest.Config, stopCh <-chan struct{}) error {
	return nil
}
