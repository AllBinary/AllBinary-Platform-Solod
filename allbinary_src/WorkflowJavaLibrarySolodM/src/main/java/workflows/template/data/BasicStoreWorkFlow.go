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
// jpackage workflows.template.data
// jclass BasicStoreWorkFlow extends BasicWorkFlow implements StoreWorkFlowInterface
var BasicStoreWorkFlow__sinit int64 = 0
func BasicStoreWorkFlow__clinit() int64 {
	if (BasicStoreWorkFlow__sinit != 0) {
		return 0
	}
	BasicStoreWorkFlow__sinit = 1
	BasicWorkFlow__clinit()
	return 0
	return 0
}
func BasicStoreWorkFlow__initFields(this int64) int64 {
	return 0
	return 0
}
func BasicStoreWorkFlow__init_2(this int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	BasicWorkFlow__init_2(this, l_propertiesHashMap, l_pageContext)
	if (jexc != 0) {
		return 0
	}
	BasicStoreWorkFlow__initFields(this)
	return 0
	return 0
}
func BasicStoreWorkFlow__new_2(p_propertiesHashMap int64, p_pageContext int64) int64 {
	BasicStoreWorkFlow__clinit()
	var this int64 = jnew(jcid_BasicStoreWorkFlow, jsize_BasicStoreWorkFlow)
	_ = this
	BasicStoreWorkFlow__init_2(this, p_propertiesHashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicStoreWorkFlow__m_getStoreName_0(this int64) int64 {
	return jm_get_1__hS(jm_getPropertiesHashMap_0(this), jgetf_NAME(StoreFrontData__s_getInstance_0()))
	return 0
	return 0
}

