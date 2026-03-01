package main

import (
	"context"
	"flag"
	"fmt"
	"path/filepath"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

func main() {
	var defaultKubeConfigPath string
	if home := homedir.HomeDir(); home != "" {
		// ホームディレクトリからkubeconfigのパスを構築 (~/.kube/config)
		defaultKubeConfigPath = filepath.Join(home, ".kube", "config")
	}

	// kubeconfigフラグを設定
	// https://pkg.go.dev/flag#String
	kubeconfig := flag.String("kubeconfig", defaultKubeConfigPath, "kubeconfig config file")
	flag.Parse()

	// kubeconfigファイルからKubernetesクライアントの設定を構築
	config, _ := clientcmd.BuildConfigFromFlags("", *kubeconfig)

	// Kubernetesクライアントセットを作成
	clientset, _ := kubernetes.NewForConfig(config)

	// すべての名前空間からPodオブジェクトのリストを取得
	pods, _ := clientset.CoreV1().Pods("").List(context.Background(), metav1.ListOptions{})

	// Podオブジェクトを表示
	fmt.Println("INDEX\tNAMESPACE\tNAME")
	for i, pod := range pods.Items {
		fmt.Printf("%d\t%s\t%s\n", i, pod.GetNamespace(), pod.GetName())
	}
}
