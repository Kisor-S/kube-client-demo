package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

func main() {

	// 1️⃣ Read kubeconfig path and namespace from command-line flags
	kubeconfig := flag.String("kubeconfig", filepath.Join(homeDir(), ".kube", "config"), "absolute path to the kubeconfig file")
	namespace := flag.String("namespace", "default", "Namespace to list pods from")
	flag.Parse()

	// 2️⃣ Load Kubernetes config from kubeconfig file
	config, err := clientcmd.BuildConfigFromFlags("", *kubeconfig)
	if err != nil {
		panic(fmt.Errorf("error loading kubeconfig: %v", err))
	}

	// 3️⃣ Create a new Kubernetes clientset
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		panic(fmt.Errorf("error creating clientset: %v", err))
	}

	// 4️⃣ Get a list of pods from the chosen namespace
	pods, err := clientset.CoreV1().Pods(*namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(fmt.Errorf("error listing pods: %v", err))
	}

	// 5️⃣ Print some details for each pod
	fmt.Printf("Pods in namespace %q:\n", *namespace)
	for _, pod := range pods.Items {
		fmt.Printf("-- Name: %s, Phase: %s\n", pod.Name, pod.Status.Phase)
	}

}

// Helper function to get home directory (works on Linux, macOS, Windows)
func homeDir() string {
	if h := os.Getenv("HOME"); h != "" {
		return h
	}
	return os.Getenv("USERPROFILE") // Windows fallback
}
