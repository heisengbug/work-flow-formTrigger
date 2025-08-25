package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Netflix/go-env"
	"github.com/go-kit/log"
	"go.temporal.io/sdk/client"
	temporalWorkflow "go.temporal.io/sdk/workflow"

	rdsDbLib "github.com/sugerio/workflow-service-trial/rds-db/lib"
	"github.com/sugerio/workflow-service-trial/service/workflow_service/api"
	workflowTemporal "github.com/sugerio/workflow-service-trial/service/workflow_service/temporal"

	awsLib "github.com/sugerio/workflow-service-trial/shared/aws_lib"
	"github.com/sugerio/workflow-service-trial/shared/structs"
	sharedTemporal "github.com/sugerio/workflow-service-trial/shared/temporal"
)

func main() {
	fmt.Println("🚀 启动 Workflow Service...")

	ctx, cancelCtx := context.WithCancel(context.Background())
	defer cancelCtx()

	// 设置优雅关闭
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// 设置Logger
	logger := log.NewJSONLogger(os.Stdout)
	logger = log.With(logger, "app", "workflow-service")

	// 设置环境变量（开发模式）
	structs.SetupLocalEnvironmentVariables()

	// 获取环境变量
	environment := structs.Environment{}
	envSet, err := env.UnmarshalFromEnviron(&environment)
	if err != nil {
		panic(fmt.Sprintf("Failed to Fetch Environment Variables: %v", err))
	}
	environment.Extras = envSet

	fmt.Printf("🌍 Environment: %s\n", environment.Env)
	fmt.Printf("🔌 Service Port: %s\n", environment.ServicePort.WorkflowService)

	// 创建RDS数据库连接
	writeDB, readDB, err := structs.ConnectRdsDbWithRead(&environment)
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to database: %v", err))
	}
	defer writeDB.Close()
	if readDB != writeDB {
		defer readDB.Close()
	}

	rdsDbQueries := rdsDbLib.New(writeDB)
	readRdsDbQueries := rdsDbLib.New(readDB)
	fmt.Println("📦 Connected to PostgreSQL database")

	// 创建Temporal客户端
	temporalClient, err := client.Dial(
		client.Options{
			HostPort: environment.Temporal.HostPort,
			ContextPropagators: []temporalWorkflow.ContextPropagator{
				sharedTemporal.NewCommonContextPropagator(),
			},
			Namespace: "default",
		},
	)
	if err != nil {
		panic(fmt.Sprintf("Failed to connect temporal client: %v", err))
	}
	defer temporalClient.Close()
	fmt.Println("⏰ Connected to Temporal server")

	// 启动Temporal Worker
	temporalWorker, err := workflowTemporal.InitiateTemporalWorker(temporalClient)
	if err != nil {
		panic(fmt.Sprintf("Failed to initiate Temporal Worker: %v", err))
	}
	defer temporalWorker.Stop()
	fmt.Println("👷 Temporal Worker started")

	// 初始化AWS SDK客户端（本地开发可选）
	var awsSdkClients *awsLib.AwsSdkClients
	// 在本地开发环境中，AWS SDK客户端是可选的
	fmt.Println("☁️  AWS SDK clients (optional for local development)")

	// 创建并启动WorkflowService
	workflowService := api.NewWorkflowService(
		ctx,
		logger,
		&environment,
		awsSdkClients,
		rdsDbQueries,
		readRdsDbQueries,
		temporalClient,
	)

	err = workflowService.Start()
	if err != nil {
		panic(fmt.Sprintf("Failed to start workflow service: %v", err))
	}

	fmt.Printf("🎉 Workflow Service started successfully on %s\n", environment.ServicePort.WorkflowService)
	fmt.Printf("📋 Form Trigger URL format: http://localhost%s/workflow/public/webhook/workflow/{workflowId}/node/{nodeId}?webhookId={webhookId}\n", environment.ServicePort.WorkflowService)
	fmt.Println("🔍 Press Ctrl+C to stop the service")

	// 等待关闭信号
	go func() {
		<-sigChan
		fmt.Println("\n🛑 Shutting down gracefully...")
		workflowService.Close()
		cancelCtx()
	}()

	// 阻塞主goroutine
	<-ctx.Done()
	fmt.Println("✅ Workflow Service stopped")
}
