package handlers

import (
    "context"
    "net/http"
    "temporal-poc/database"
    "temporal-poc/models"
    "temporal-poc/workflows"

    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    "go.temporal.io/sdk/client"
)

type OrderHandler struct {
    db             *database.Database
    temporalClient client.Client
}

func NewOrderHandler(db *database.Database, temporalClient client.Client) *OrderHandler {
    return &OrderHandler{
        db:             db,
        temporalClient: temporalClient,
    }
}

// CreateOrder handles order creation and starts the Temporal workflow
func (h *OrderHandler) CreateOrder(c *gin.Context) {
    var req models.CreateOrderRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Get product information to calculate amount
    inventory, err := h.db.GetInventory(req.ProductID)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
        return
    }

    // Check inventory availability
    if inventory.Quantity < req.Quantity {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Insufficient inventory", 
            "available": inventory.Quantity, 
            "requested": req.Quantity,
        })
        return
    }

    // Generate order ID
    orderID := "ORD-" + uuid.New().String()
    
    // Calculate total amount
    totalAmount := inventory.Price * float64(req.Quantity)

    // Prepare workflow input
    workflowInput := models.OrderProcessingInput{
        OrderID:   orderID,
        UserID:    req.UserID,
        ProductID: req.ProductID,
        Quantity:  req.Quantity,
        Amount:    totalAmount,
    }

    // Start Temporal workflow
    workflowOptions := client.StartWorkflowOptions{
        ID:        orderID,
        TaskQueue: "order-processing",
    }

    workflowRun, err := h.temporalClient.ExecuteWorkflow(
        context.Background(), 
        workflowOptions, 
        workflows.OrderProcessingWorkflow, 
        workflowInput,
    )
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to start order processing"})
        return
    }

    response := models.CreateOrderResponse{
        OrderID: orderID,
        Message: "Order processing started successfully",
    }

    c.Header("X-Workflow-ID", workflowRun.GetID())
    c.Header("X-Workflow-Run-ID", workflowRun.GetRunID())
    c.JSON(http.StatusCreated, response)
}

// GetAllOrders retrieves all orders
func (h *OrderHandler) GetAllOrders(c *gin.Context) {
    orders, err := h.db.GetAllOrders()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve orders"})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"orders": orders})
}

// GetOrder retrieves a specific order
func (h *OrderHandler) GetOrder(c *gin.Context) {
    orderID := c.Param("orderID")
    
    order, err := h.db.GetOrder(orderID)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
        return
    }
    
    c.JSON(http.StatusOK, order)
}

// GetOrderStatus retrieves order status
func (h *OrderHandler) GetOrderStatus(c *gin.Context) {
    orderID := c.Param("orderID")
    
    order, err := h.db.GetOrder(orderID)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "order_id": order.OrderID,
        "status":   order.Status,
        "updated_at": order.UpdatedAt,
    })
}

// GetWorkflowStatus retrieves Temporal workflow status
func (h *OrderHandler) GetWorkflowStatus(c *gin.Context) {
    workflowID := c.Param("workflowID")
    
    // Get workflow execution using DescribeWorkflowExecution
    description, err := h.temporalClient.DescribeWorkflowExecution(context.Background(), workflowID, "")
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Workflow not found", "details": err.Error()})
        return
    }
    
    response := gin.H{
        "workflow_id": description.WorkflowExecutionInfo.Execution.WorkflowId,
        "run_id":      description.WorkflowExecutionInfo.Execution.RunId,
        "status":      description.WorkflowExecutionInfo.Status.String(),
        "start_time":  description.WorkflowExecutionInfo.StartTime,
    }
    
    // Add close time if workflow is closed
    if description.WorkflowExecutionInfo.CloseTime != nil {
        response["close_time"] = description.WorkflowExecutionInfo.CloseTime
    }
    
    // Add execution time if available
    if description.WorkflowExecutionInfo.StartTime != nil && description.WorkflowExecutionInfo.CloseTime != nil {
        duration := description.WorkflowExecutionInfo.CloseTime.Sub(*description.WorkflowExecutionInfo.StartTime)
        response["execution_duration"] = duration.String()
    }
    
    c.JSON(http.StatusOK, response)
}

// SendWorkflowSignal sends a signal to a running workflow
func (h *OrderHandler) SendWorkflowSignal(c *gin.Context) {
    workflowID := c.Param("workflowID")
    
    var signalData struct {
        SignalName string      `json:"signal_name" binding:"required"`
        Data       interface{} `json:"data"`
    }
    
    if err := c.ShouldBindJSON(&signalData); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    err := h.temporalClient.SignalWorkflow(
        context.Background(), 
        workflowID, 
        "", 
        signalData.SignalName, 
        signalData.Data,
    )
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send signal"})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "Signal sent successfully"})
}

// GetInventory retrieves product inventory
func (h *OrderHandler) GetInventory(c *gin.Context) {
    productID := c.Param("productID")
    
    inventory, err := h.db.GetInventory(productID)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
        return
    }
    
    c.JSON(http.StatusOK, inventory)
}