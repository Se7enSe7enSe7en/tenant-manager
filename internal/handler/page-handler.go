package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/Se7enSe7enSe7en/tenant-manager/internal/ctxkeys"
	"github.com/Se7enSe7enSe7en/tenant-manager/internal/errs"
	"github.com/Se7enSe7enSe7en/tenant-manager/internal/service"
	"github.com/Se7enSe7enSe7en/tenant-manager/internal/store"
	"github.com/Se7enSe7enSe7en/tenant-manager/internal/utils"
	"github.com/Se7enSe7enSe7en/tenant-manager/internal/web/components/propertycard"
	"github.com/Se7enSe7enSe7en/tenant-manager/internal/web/components/tenantcard"
	"github.com/Se7enSe7enSe7en/tenant-manager/internal/web/page"
	"github.com/google/uuid"
	"github.com/starfederation/datastar-go/datastar"
)

type PageHandler struct {
	PropertyService service.PropertyService
	LeaseService    service.LeaseService
}

func NewPageHandler(propertyService service.PropertyService, leaseService service.LeaseService) *PageHandler {
	return new(PageHandler{
		PropertyService: propertyService,
		LeaseService:    leaseService,
	})
}

func (h *PageHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	page.LoginPage().Render(r.Context(), w)
}

func (h *PageHandler) RegisterPage(w http.ResponseWriter, r *http.Request) {
	page.RegisterPage().Render(r.Context(), w)
}

func (h *PageHandler) getDashboardData(ctx context.Context, userId uuid.UUID) (page.DashboardPageProps, error) {
	// get lease list from db
	dbLeaseList, err := h.LeaseService.ListLease(ctx, userId)
	if err != nil {
		return page.DashboardPageProps{}, err
	}

	// convert []repo.Lease -> []component.TenantCardProps
	tenantList := make([]tenantcard.TenantCardProps, len(dbLeaseList))
	for i, l := range dbLeaseList {
		tenantList[i] = tenantcard.TenantCardProps{
			// tenant
			Id:          l.TenantID.UUID.String(),
			Name:        *l.TenantName,
			Email:       l.TenantEmail,
			PhoneNumber: l.TenantPhoneNumber,

			// lease
			LeaseId:            l.ID.String(),
			Unit:               *l.PropertyName,
			Status:             utils.ComputeStatus(l.ExpiryDate),
			RentAmount:         l.PropertyRentAmount.Decimal.String(),
			NextDueDate:        l.ExpiryDate.Format("Jan-02-2006"),
			DepositAmount:      l.DepositAmount.String(),
			IsAdvanceMonthPaid: l.IsMonthAdvance,
		}
	}

	// get property list from db
	dbPropertyList, err := h.PropertyService.ListUnoccupiedProperty(ctx, userId)
	if err != nil {
		return page.DashboardPageProps{}, err
	}

	// convert dbProperty for property in front end
	propertyList := make([]propertycard.PropertyCardProps, len(dbPropertyList))
	for i, dbProperty := range dbPropertyList {

		propertyList[i] = propertycard.PropertyCardProps{
			Id:         dbProperty.ID.String(),
			Name:       dbProperty.Name,
			RentAmount: dbProperty.RentAmount.String(),
			Address:    *dbProperty.Address,
		}
	}

	// for stat card
	stats, err := h.LeaseService.GetCountLeaseWithTenantStats(ctx, userId)
	if err != nil {
		return page.DashboardPageProps{}, err
	}
	statCardList := page.StatCardListProps{
		TotalTenants:       stats.TotalTenants,
		TotalPaidTenants:   stats.TotalPaidTenants,
		TotalUnpaidTenants: stats.TotalUnpaidTenants,
		TotalLateTenants:   stats.TotalLateTenants,
	}

	return page.DashboardPageProps{
		CardListProps: page.CardListProps{
			PropertyList: propertyList,
			TenantList:   tenantList,
		},
		StatCardList: statCardList,
	}, nil
}

func (h *PageHandler) DashboardPage(w http.ResponseWriter, r *http.Request) {
	// get user, "ok" is not needed since this handler is already protected from the middleware
	user, ok := ctxkeys.UserFrom(r.Context())
	if !ok {
		http.Error(w, "no user", http.StatusInternalServerError)
		return
	}

	dashboardData, err := h.getDashboardData(r.Context(), user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// return tenant page with context in an HTTP response
	page.DashboardPage(dashboardData).Render(context.Background(), w)
}

// TODO: notice this is an almost exact copy of DashboardPage() func above, extract the duplicate code into a helper function
func (h *PageHandler) DashboardContent(w http.ResponseWriter, r *http.Request) {
	// get user, "ok" is not needed since this handler is already protected from the middleware
	user, ok := ctxkeys.UserFrom(r.Context())
	if !ok {
		http.Error(w, "no user", http.StatusInternalServerError)
		return
	}

	dashboardData, err := h.getDashboardData(r.Context(), user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// patch the updated content
	sse := datastar.NewSSE(w, r)

	sse.PatchElementTempl(page.CardList(dashboardData.CardListProps))
	sse.PatchElementTempl(page.StatCardList(dashboardData.StatCardList))

}

func (h *PageHandler) CreatePropertyPage(w http.ResponseWriter, r *http.Request) {
	page.CreatePropertyPage().Render(r.Context(), w)
}

func (h *PageHandler) CreateTenantPage(w http.ResponseWriter, r *http.Request) {
	propertyId := r.URL.Query().Get("property_id")

	// type conversion
	propertyIdUuid, err := uuid.Parse(propertyId)
	if err != nil {
		errs.Http(w, r, err, http.StatusInternalServerError)
		return
	}

	property, err := h.PropertyService.GetProperty(r.Context(), propertyIdUuid)
	if err != nil {
		errs.Http(w, r, err, http.StatusInternalServerError)
		return
	}

	page.CreateTenantPage(page.CreateTenantPageProps{
		PropertyId:           propertyId,
		DefaultDepositAmount: property.RentAmount.InexactFloat64(),
	}).Render(r.Context(), w)
}

func (h *PageHandler) DetailsTenantPage(w http.ResponseWriter, r *http.Request) {
	leaseId := r.PathValue("id") // TODO: refactor this to tenantId when we have a way to get tenant and lease details from TenantService
	leaseIdUuid, err := uuid.Parse(leaseId)
	if err != nil {
		errs.Http(w, r, err, http.StatusBadRequest)
		return
	}

	// get tenant and lease details from db
	lease, err := h.LeaseService.GetLease(r.Context(), leaseIdUuid) // TODO: refactor this into TenantService.GetTenantWithLease instead
	if err != nil {
		errs.Http(w, r, err, http.StatusInternalServerError)
		return
	}

	// get property details from db
	property, err := h.PropertyService.GetProperty(r.Context(), lease.PropertyID.UUID)
	if err != nil {
		errs.Http(w, r, err, http.StatusInternalServerError)
		return
	}

	page.DetailsTenantPage(page.DetailsTenantPageProps{
		TenantSignals: store.TenantSignals{
			PropertyId:      lease.PropertyID.UUID.String(),
			Name:            utils.Deref(lease.TenantName),
			Email:           utils.Deref(lease.TenantEmail),
			PhoneNumber:     utils.Deref(lease.TenantPhoneNumber),
			ExpectedRentDay: int(lease.ExpectedRentDay),
			StartDate:       lease.StartDate.Format("2006-01-02"), // TODO: create a util helper function
			IsMonthAdvance:  lease.IsMonthAdvance,
			DepositAmount:   lease.DepositAmount.InexactFloat64(),
			NextDueDate:     lease.ExpiryDate.Format("2006-01-02"),
			FormError:       "",
		},
		PropertySignals: store.PropertySignals{
			Name:       property.Name,
			RentAmount: property.RentAmount.InexactFloat64(),
			Address:    utils.Deref(property.Address),
			FormError:  "",
		},
	}).Render(r.Context(), w)
}

func (h *PageHandler) CreateTradePage(w http.ResponseWriter, r *http.Request) {
	leaseId := r.URL.Query().Get("lease_id")

	leaseIdUuid, err := uuid.Parse(leaseId)
	if err != nil {
		errs.Http(w, r, err, http.StatusInternalServerError)
		return
	}

	// get tenant details using id
	// get property details from the connected property
	leaseDetails, err := h.LeaseService.GetLease(r.Context(), leaseIdUuid)
	if err != nil {
		errs.Http(w, r, err, http.StatusInternalServerError)
		return
	}

	page.CreateTradePage(page.CreateTradePageProps{
		LeaseId:      leaseId,
		TenantName:   utils.Deref(leaseDetails.TenantName),
		PropertyName: utils.Deref(leaseDetails.PropertyName),

		// current month until next month (prev rent day to next rent day)
		RentValidityPeriod: leaseDetails.ExpiryDate.Format("Jan-02-2006") + " to " + utils.ComputeNextExpiryDate(leaseDetails.ExpiryDate, int(leaseDetails.ExpectedRentDay)).Format("Jan-02-2006"),
		RentAmount:         leaseDetails.PropertyRentAmount.Decimal.String(),
		TransactionDate:    time.Now().Format("Jan-02-2006"),
	}).Render(r.Context(), w)
}
