//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.business.context.modules.storefront.statistics.orders.history
// jclass StoreFrontOrdersHistoryStatisticsData extends Object
// jfield StoreFrontOrdersHistoryStatisticsData NAME NUMBEROFORDERS SUBTOTAL SHIPPINGCOST TAXES TOTAL
var StoreFrontOrdersHistoryStatisticsData__sinit int64 = 0
var StoreFrontOrdersHistoryStatisticsData__sv_instance int64 = 0
func StoreFrontOrdersHistoryStatisticsData__sget_instance() int64 {
	StoreFrontOrdersHistoryStatisticsData__clinit()
	return StoreFrontOrdersHistoryStatisticsData__sv_instance
	return 0
}
func StoreFrontOrdersHistoryStatisticsData__sset_instance(v int64) int64 {
	StoreFrontOrdersHistoryStatisticsData__clinit()
	StoreFrontOrdersHistoryStatisticsData__sv_instance = v
	return v
	return 0
}
func StoreFrontOrdersHistoryStatisticsData__clinit() int64 {
	if (StoreFrontOrdersHistoryStatisticsData__sinit != 0) {
		return 0
	}
	StoreFrontOrdersHistoryStatisticsData__sinit = 1
	Object__clinit()
	StoreFrontOrdersHistoryStatisticsData__sv_instance = StoreFrontOrdersHistoryStatisticsData__new_0()
	return 0
	return 0
}
func StoreFrontOrdersHistoryStatisticsData__initFields(this int64) int64 {
	StoreFrontOrdersHistoryStatisticsData__uset_NAME(this, jr_literal(&jls_1271aa94b9cf, "STOREFRONT_ORDERS_HISTORY_STATISTICS_NAME"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontOrdersHistoryStatisticsData__uset_NUMBEROFORDERS(this, jr_literal(&jls_f7c3100c0ebd, "STOREFRONT_ORDERS_HISTORY_STATISTICS_NUMBER_OF_ORDERS"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontOrdersHistoryStatisticsData__uset_SUBTOTAL(this, jr_literal(&jls_ef466990fa07, "STOREFRONT_ORDERS_HISTORY_STATISTICS_SUBTOTAL"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontOrdersHistoryStatisticsData__uset_SHIPPINGCOST(this, jr_literal(&jls_d6f19fc8eeb2, "STOREFRONT_ORDERS_HISTORY_STATISTICS_SHIPPINGCOST"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontOrdersHistoryStatisticsData__uset_TAXES(this, jr_literal(&jls_ad36443e08c9, "STOREFRONT_ORDERS_HISTORY_STATISTICS_TAXES"))
	if (jexc != 0) {
		return 0
	}
	StoreFrontOrdersHistoryStatisticsData__uset_TOTAL(this, jr_literal(&jls_ad4691b98fa2, "STOREFRONT_ORDERS_HISTORY_STATISTICS_TOTAL"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFrontOrdersHistoryStatisticsData__s_getInstance_0() int64 {
	StoreFrontOrdersHistoryStatisticsData__clinit()
	return StoreFrontOrdersHistoryStatisticsData__sget_instance()
	return 0
	return 0
}
func StoreFrontOrdersHistoryStatisticsData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreFrontOrdersHistoryStatisticsData__initFields(this)
	return 0
	return 0
}
func StoreFrontOrdersHistoryStatisticsData__new_0() int64 {
	StoreFrontOrdersHistoryStatisticsData__clinit()
	var this int64 = jnew(jcid_StoreFrontOrdersHistoryStatisticsData, jsize_StoreFrontOrdersHistoryStatisticsData)
	_ = this
	StoreFrontOrdersHistoryStatisticsData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_1271aa94b9cf int64 = 0
var jls_f7c3100c0ebd int64 = 0
var jls_ef466990fa07 int64 = 0
var jls_d6f19fc8eeb2 int64 = 0
var jls_ad36443e08c9 int64 = 0
var jls_ad4691b98fa2 int64 = 0

