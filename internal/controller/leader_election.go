package controller

import ctrl "sigs.k8s.io/controller-runtime"

// LeaderElectionID names the Lease replicas compete for.
const LeaderElectionID = "kubeassistant.taumatix.dev"

// WithLeaderElection turns leader election on in opts. An empty namespace is
// the pod's own, which only works in a cluster.
//
// The lease is released on a clean stop, which is safe only because Session
// has already reported offline and disconnected by then: controller-runtime
// stops leader-election Runnables before it gives up the lease. A standby then
// takes over at once instead of waiting out the lease.
func WithLeaderElection(opts ctrl.Options, namespace string) ctrl.Options {
	opts.LeaderElection = true
	opts.LeaderElectionID = LeaderElectionID
	opts.LeaderElectionNamespace = namespace
	opts.LeaderElectionReleaseOnCancel = true
	return opts
}
