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
// jpackage org.allbinary.business.context.modules.storefront.statistics.advertisements
// jclass StoreFrontAdvertisementsStatisticsView extends Object implements DomNodeInterface
// jfield StoreFrontAdvertisementsStatisticsView storeFrontAdvertisementsStatisticsInterface
var StoreFrontAdvertisementsStatisticsView__sinit int64 = 0
func StoreFrontAdvertisementsStatisticsView__clinit() int64 {
	if (StoreFrontAdvertisementsStatisticsView__sinit != 0) {
		return 0
	}
	StoreFrontAdvertisementsStatisticsView__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func StoreFrontAdvertisementsStatisticsView__initFields(this int64) int64 {
	return 0
	return 0
}
func StoreFrontAdvertisementsStatisticsView__init_1(this int64, p_storeFrontAdvertisementsStatisticsInterface int64) int64 {
	var l_storeFrontAdvertisementsStatisticsInterface int64 = p_storeFrontAdvertisementsStatisticsInterface
	_ = l_storeFrontAdvertisementsStatisticsInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreFrontAdvertisementsStatisticsView__initFields(this)
	StoreFrontAdvertisementsStatisticsView__uset_storeFrontAdvertisementsStatisticsInterface(this, l_storeFrontAdvertisementsStatisticsInterface)
	return 0
	return 0
}
func StoreFrontAdvertisementsStatisticsView__new_1(p_storeFrontAdvertisementsStatisticsInterface int64) int64 {
	StoreFrontAdvertisementsStatisticsView__clinit()
	var this int64 = jnew(jcid_StoreFrontAdvertisementsStatisticsView, jsize_StoreFrontAdvertisementsStatisticsView)
	_ = this
	StoreFrontAdvertisementsStatisticsView__init_1(this, p_storeFrontAdvertisementsStatisticsInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreFrontAdvertisementsStatisticsView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_hashMap int64 = jm_toHashMap_0(StoreFrontAdvertisementsStatisticsView__uget_storeFrontAdvertisementsStatisticsInterface(this))
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	var l_node int64 = ModDomHelper__s_createNameValueNodes_3__hOSO(l_document, jgetf_NAME(StoreFrontAdvertisementsStatisticsData__s_getInstance_0()), l_hashMap)
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}

