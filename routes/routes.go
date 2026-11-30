package routes

import (
	"stockmate-backend/handlers"
	"stockmate-backend/middleware"

	"github.com/gin-gonic/gin"
)

// Setup registers all API routes.
func Setup(r *gin.Engine) {
	api := r.Group("/api")

	// Public.
	api.POST("/register", handlers.Register)
	api.POST("/login", handlers.Login)
	api.POST("/midtrans/notification", handlers.MidtransNotification)

	// Protected.
	auth := api.Group("")
	auth.Use(middleware.Auth())
	{
		auth.GET("/me", handlers.Me)

		// Tenant profile (store settings + accent color).
		auth.GET("/tenant", handlers.GetMyTenant)
		auth.PUT("/tenant", middleware.RequireOwner(), middleware.RequireSubscription(), handlers.UpdateMyTenant)

		// Team (owner and staff list, owner only for write).
		auth.GET("/team", handlers.ListTeam)
		auth.POST("/team/invite", middleware.RequireOwner(), handlers.InviteStaff)
		auth.PUT("/team/:id", middleware.RequireOwner(), handlers.UpdateStaff)
		auth.DELETE("/team/:id", middleware.RequireOwner(), handlers.RemoveStaff)

		// Branches (multi cabang). Read for all, write owner only.
		auth.GET("/branches", handlers.ListBranches)
		auth.POST("/branches", middleware.RequireSubscription(), middleware.RequireOwner(), handlers.CreateBranch)
		auth.PUT("/branches/:id", middleware.RequireSubscription(), middleware.RequireOwner(), handlers.UpdateBranch)
		auth.DELETE("/branches/:id", middleware.RequireSubscription(), middleware.RequireOwner(), handlers.DeleteBranch)

		// Devices (push notif).
		auth.POST("/devices", handlers.RegisterDevice)
		auth.POST("/devices/test", handlers.TestPush)

		// Products. Staff cannot delete.
		auth.GET("/products", handlers.ListProducts)
		auth.GET("/products/low-stock", handlers.LowStock)
		auth.GET("/products/barcode/:barcode", handlers.GetByBarcode)
		auth.GET("/products/:id", handlers.GetProduct)
		auth.POST("/products", middleware.RequireSubscription(), handlers.CreateProduct)
		auth.PUT("/products/:id", middleware.RequireSubscription(), handlers.UpdateProduct)
		auth.POST("/products/:id/favorite", handlers.ToggleFavorite)
		auth.DELETE("/products/:id", middleware.RequireSubscription(), middleware.RequireOwner(), handlers.DeleteProduct)

		// Stock.
		auth.POST("/stock/masuk", middleware.RequireSubscription(), handlers.StockIn)
		auth.POST("/stock/keluar", middleware.RequireSubscription(), handlers.StockOut)
		auth.POST("/stock/opname", middleware.RequireSubscription(), handlers.StockOpname)
		auth.GET("/stock/movements", handlers.ListMovements)

		// Suppliers + purchases. Staff cannot delete supplier.
		auth.GET("/suppliers", handlers.ListSuppliers)
		auth.POST("/suppliers", middleware.RequireSubscription(), handlers.CreateSupplier)
		auth.GET("/suppliers/:id", handlers.GetSupplier)
		auth.PUT("/suppliers/:id", middleware.RequireSubscription(), handlers.UpdateSupplier)
		auth.DELETE("/suppliers/:id", middleware.RequireSubscription(), middleware.RequireOwner(), handlers.DeleteSupplier)
		auth.POST("/suppliers/:id/purchases", middleware.RequireSubscription(), handlers.CreatePurchase)
		auth.GET("/suppliers/:id/purchases", handlers.SupplierPurchases)
		auth.GET("/purchases", handlers.ListPurchases)

		// Receivables (utang pelanggan, must attach to member).
		auth.GET("/receivables", handlers.ListReceivables)
		auth.GET("/receivables/summary", handlers.ReceivableSummary)
		auth.GET("/receivables/:id", handlers.GetReceivable)
		auth.POST("/receivables/:id/pay", middleware.RequireSubscription(), handlers.PayReceivable)

		// Transactions (sales). Staff kasir full access here.
		auth.POST("/transactions", middleware.RequireSubscription(), handlers.CreateTransaction)
		auth.GET("/transactions", handlers.ListTransactions)
		auth.GET("/transactions/:id", handlers.GetTransaction)
		auth.POST("/transactions/:id/return", middleware.RequireSubscription(), handlers.CreateReturn)
		auth.GET("/transactions/:id/returns", handlers.TransactionReturns)
		auth.GET("/returns", handlers.ListReturns)

		// Coupons (scheduled promo). Staff can read and validate, owner manages.
		auth.GET("/coupons", handlers.ListCoupons)
		auth.GET("/coupons/validate", handlers.ValidateCoupon)
		auth.POST("/coupons", middleware.RequireSubscription(), middleware.RequireOwner(), handlers.CreateCoupon)
		auth.PUT("/coupons/:id", middleware.RequireSubscription(), middleware.RequireOwner(), handlers.UpdateCoupon)
		auth.DELETE("/coupons/:id", middleware.RequireSubscription(), middleware.RequireOwner(), handlers.DeleteCoupon)

		// Members (loyalty).
		auth.GET("/members", handlers.ListMembers)
		auth.POST("/members", middleware.RequireSubscription(), handlers.CreateMember)
		auth.PUT("/members/:id", middleware.RequireSubscription(), handlers.UpdateMember)
		auth.DELETE("/members/:id", middleware.RequireSubscription(), middleware.RequireOwner(), handlers.DeleteMember)
		auth.GET("/members/:id/purchases", handlers.MemberPurchases)

		// Reports. Export pro only and owner only.
		auth.GET("/reports/summary", handlers.Summary)
		auth.GET("/reports/low-stock", handlers.ReportLowStock)
		auth.GET("/reports/top-products", handlers.TopProducts)
		auth.GET("/reports/restock", handlers.RestockSuggestions)
		auth.GET("/reports/export", middleware.RequireOwner(), handlers.ExportReport)

		// Subscriptions (tenant). Checkout owner only.
		auth.POST("/subscriptions", middleware.RequireOwner(), handlers.CreateSubscription)
		auth.GET("/subscriptions", handlers.ListSubscriptions)
		auth.GET("/subscriptions/active", handlers.ActiveSubscription)
		auth.GET("/subscriptions/plan", handlers.PlanInfo)
		auth.GET("/subscriptions/reminders", handlers.Reminders)

		// Audit logs (tenant scope).
		auth.GET("/audit-logs", handlers.ListAuditLogs)

		// Feedback (tenant).
		auth.POST("/feedback", handlers.CreateFeedback)
		auth.GET("/feedback", handlers.ListMyFeedback)

		// Admin app.
		admin := auth.Group("/admin")
		admin.Use(middleware.AdminOnly())
		{
			admin.GET("/tenants", handlers.AdminListTenants)
			admin.POST("/tenants/:id/extend", handlers.AdminExtendTenant)
			admin.POST("/tenants/:id/block", handlers.AdminBlockTenant)
			admin.GET("/stats", handlers.AdminStats)
			admin.GET("/users", handlers.AdminListUsers)
			admin.GET("/members", handlers.AdminListMembers)
			admin.GET("/members/stats", handlers.AdminMemberStats)
			admin.GET("/receivables", handlers.AdminListReceivables)
			admin.POST("/digest/run", handlers.AdminRunDigest)
			admin.GET("/coupons", handlers.AdminListCoupons)
			admin.GET("/reports/export", handlers.AdminExportReport)
			admin.GET("/transactions", handlers.AdminListTransactions)
			admin.GET("/audit-logs", handlers.AdminListAuditLogs)
			admin.GET("/subscriptions", handlers.AdminListSubscriptions)
			admin.GET("/payments", handlers.AdminListSubscriptions)
			admin.GET("/feedback", handlers.AdminListFeedback)
			admin.GET("/feedbacks", handlers.AdminListFeedback)
			admin.PUT("/feedback/:id", handlers.AdminUpdateFeedback)
			admin.PUT("/feedbacks/:id", handlers.AdminUpdateFeedback)
			admin.PATCH("/feedback/:id", handlers.AdminUpdateFeedback)
			admin.PATCH("/feedbacks/:id", handlers.AdminUpdateFeedback)
			admin.GET("/branches", handlers.AdminListBranches)
		}

		// Aliases for mobile client compatibility.
		auth.POST("/auth/register", handlers.Register)
		auth.POST("/auth/login", handlers.Login)
		auth.GET("/auth/me", handlers.Me)
	}
}
