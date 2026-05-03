package enum

const (
	StatusCreated                         = "CREATED"
	StatusApproved                        = "APPROVED"
	StatusRejected                        = "REJECTED"
	StatusProblem                         = "PROBLEM"
	StatusReceivedInWarehouseByPlaces     = "RECEIVED_IN_WAREHOUSE_BY_PLACES"
	StatusPresorted                       = "PRESORTED"
	StatusReceivedInWarehouseInDetails    = "RECEIVED_IN_WAREHOUSE_IN_DETAILS"
	StatusSortedInWarehouse               = "SORTED_IN_WAREHOUSE"
	StatusPlacedInConsolidationCell       = "PLACED_IN_CONSOLIDATION_CELL_IN_WAREHOUSE"
	StatusComplectedInWarehouse           = "COMPLECTED_IN_WAREHOUSE"
	StatusReadyToBeShippedFromWarehouse   = "READY_TO_BE_SHIPPED_FROM_WAREHOUSE"
	StatusPlacedInPostamat                = "PLACED_IN_POSTAMAT"
	StatusPickedUp                        = "PICKED_UP"
	StatusReadyForWithdrawFromPickupPoint = "READY_FOR_WITHDRAW_FROM_PICKUP_POINT"
	StatusWithdrawnFromPickupPoint        = "WITHDRAWN_FROM_PICKUP_POINT"
	StatusWaitingForRepickup              = "WAITING_FOR_REPICKUP"
	StatusLost                            = "LOST"
	StatusUtilized                        = "UTILIZED"
	StatusCancelled                       = "CANCELLED"
	StatusReturnedToPartner               = "RETURNED_TO_PARTNER"
)

func IsFinal(status string) bool {
	switch NormalizeStatusCode(status) {
	case StatusPickedUp, StatusUtilized, StatusCancelled, StatusReturnedToPartner:
		return true
	default:
		return false
	}
}

func NormalizeStatusCode(status string) string {
	for i := 0; i < len(status); i++ {
		if status[i] == ':' {
			s := status[:i]
			for len(s) > 0 && s[len(s)-1] == ' ' {
				s = s[:len(s)-1]
			}
			return s
		}
	}
	return status
}
