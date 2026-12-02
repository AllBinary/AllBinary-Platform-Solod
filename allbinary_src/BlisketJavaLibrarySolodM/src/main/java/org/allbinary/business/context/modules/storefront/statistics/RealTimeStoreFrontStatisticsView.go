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
// jpackage org.allbinary.business.context.modules.storefront.statistics
// jclass RealTimeStoreFrontStatisticsView extends Object implements DomNodeInterface
// jfield RealTimeStoreFrontStatisticsView storeFrontStatisticsInterface userRole
var RealTimeStoreFrontStatisticsView__sinit int64 = 0
func RealTimeStoreFrontStatisticsView__clinit() int64 {
	if (RealTimeStoreFrontStatisticsView__sinit != 0) {
		return 0
	}
	RealTimeStoreFrontStatisticsView__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func RealTimeStoreFrontStatisticsView__initFields(this int64) int64 {
	return 0
	return 0
}
func RealTimeStoreFrontStatisticsView__init_2(this int64, p_storeFrontStatisticsInterface int64, p_userRole int64) int64 {
	var l_storeFrontStatisticsInterface int64 = p_storeFrontStatisticsInterface
	_ = l_storeFrontStatisticsInterface
	var l_userRole int64 = p_userRole
	_ = l_userRole
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	RealTimeStoreFrontStatisticsView__initFields(this)
	RealTimeStoreFrontStatisticsView__uset_storeFrontStatisticsInterface(this, l_storeFrontStatisticsInterface)
	RealTimeStoreFrontStatisticsView__uset_userRole(this, l_userRole)
	return 0
	return 0
}
func RealTimeStoreFrontStatisticsView__new_2(p_storeFrontStatisticsInterface int64, p_userRole int64) int64 {
	RealTimeStoreFrontStatisticsView__clinit()
	var this int64 = jnew(jcid_RealTimeStoreFrontStatisticsView, jsize_RealTimeStoreFrontStatisticsView)
	_ = this
	RealTimeStoreFrontStatisticsView__init_2(this, p_storeFrontStatisticsInterface, p_userRole)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func RealTimeStoreFrontStatisticsView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = jm_createElement_1__hS(l_document, jgetf_NAME(StoreFrontStatisticsData__s_getInstance_0()))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_storeFrontAdvertisementsStatisticsInterface int64 = jm_getAdvertisements_0(RealTimeStoreFrontStatisticsView__uget_storeFrontStatisticsInterface(this))
	_ = l_storeFrontAdvertisementsStatisticsInterface
	if (jexc != 0) {
		return 0
	}
	var l_storeFrontAdvertisementsStatisticsDomNodeInterface int64 = StoreFrontAdvertisementsStatisticsView__new_1(l_storeFrontAdvertisementsStatisticsInterface)
	_ = l_storeFrontAdvertisementsStatisticsDomNodeInterface
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(l_storeFrontAdvertisementsStatisticsDomNodeInterface, l_document))
	if (jexc != 0) {
		return 0
	}
	var l_storeFrontInventoryStatisticsInterface int64 = jm_getInventory_0(RealTimeStoreFrontStatisticsView__uget_storeFrontStatisticsInterface(this))
	_ = l_storeFrontInventoryStatisticsInterface
	if (jexc != 0) {
		return 0
	}
	var l_storeFrontInventoryStatisticsDomNodeInterface int64 = StoreFrontInventoryStatisticsView__new_1(l_storeFrontInventoryStatisticsInterface)
	_ = l_storeFrontInventoryStatisticsDomNodeInterface
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(l_storeFrontInventoryStatisticsDomNodeInterface, l_document))
	if (jexc != 0) {
		return 0
	}
	var l_storeFrontOrdersHistoryStatisticsInterface int64 = jm_getOrders_0(RealTimeStoreFrontStatisticsView__uget_storeFrontStatisticsInterface(this))
	_ = l_storeFrontOrdersHistoryStatisticsInterface
	if (jexc != 0) {
		return 0
	}
	var l_storeFrontOrdersHistoryStatisticsDomNodeInterface int64 = StoreFrontOrdersHistoryStatisticsView__new_1(l_storeFrontOrdersHistoryStatisticsInterface)
	_ = l_storeFrontOrdersHistoryStatisticsDomNodeInterface
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(l_storeFrontOrdersHistoryStatisticsDomNodeInterface, l_document))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((RealTimeStoreFrontStatisticsView__uget_userRole(this) == jgetf_ADMINISTRATOR(UserRoleFactory__s_getInstance_0())))) {
		var l_storeFrontUsersStatisticsInterface int64 = jm_getUsers_0(RealTimeStoreFrontStatisticsView__uget_storeFrontStatisticsInterface(this))
		_ = l_storeFrontUsersStatisticsInterface
		if (jexc != 0) {
			return 0
		}
		var l_storeFrontUsersStatisticsDomNodeInterface int64 = StoreFrontUsersStatisticsView__new_1(l_storeFrontUsersStatisticsInterface)
		_ = l_storeFrontUsersStatisticsDomNodeInterface
		if (jexc != 0) {
			return 0
		}
		jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(l_storeFrontUsersStatisticsDomNodeInterface, l_document))
		if (jexc != 0) {
			return 0
		}
	}
	return l_node
	return 0
	return 0
}

