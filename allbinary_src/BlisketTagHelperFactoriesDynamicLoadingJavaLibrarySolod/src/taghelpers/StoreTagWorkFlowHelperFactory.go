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
// jpackage taghelpers
// jclass StoreTagWorkFlowHelperFactory extends Object implements TagHelperFactoryInterface
var StoreTagWorkFlowHelperFactory__sinit int64 = 0
var StoreTagWorkFlowHelperFactory__sv_CLASSNAME int64 = 0
func StoreTagWorkFlowHelperFactory__sget_CLASSNAME() int64 {
	StoreTagWorkFlowHelperFactory__clinit()
	return StoreTagWorkFlowHelperFactory__sv_CLASSNAME
	return 0
}
func StoreTagWorkFlowHelperFactory__sset_CLASSNAME(v int64) int64 {
	StoreTagWorkFlowHelperFactory__clinit()
	StoreTagWorkFlowHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var StoreTagWorkFlowHelperFactory__sv_FACTORYNAME int64 = 0
func StoreTagWorkFlowHelperFactory__sget_FACTORYNAME() int64 {
	StoreTagWorkFlowHelperFactory__clinit()
	return StoreTagWorkFlowHelperFactory__sv_FACTORYNAME
	return 0
}
func StoreTagWorkFlowHelperFactory__sset_FACTORYNAME(v int64) int64 {
	StoreTagWorkFlowHelperFactory__clinit()
	StoreTagWorkFlowHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func StoreTagWorkFlowHelperFactory__clinit() int64 {
	if (StoreTagWorkFlowHelperFactory__sinit != 0) {
		return 0
	}
	StoreTagWorkFlowHelperFactory__sinit = 1
	Object__clinit()
	StoreTagWorkFlowHelperFactory__sv_CLASSNAME = jr_literal(&jls_04ef1d1eeb19, "taghelpers.StoreTagWorkFlowHelper")
	StoreTagWorkFlowHelperFactory__sv_FACTORYNAME = jr_literal(&jls_bfd5ea370d5c, "taghelpers.StoreTagWorkFlowHelperFactory")
	return 0
	return 0
}
func StoreTagWorkFlowHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func StoreTagWorkFlowHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreTagWorkFlowHelperFactory__initFields(this)
	return 0
	return 0
}
func StoreTagWorkFlowHelperFactory__new_0() int64 {
	StoreTagWorkFlowHelperFactory__clinit()
	var this int64 = jnew(jcid_StoreTagWorkFlowHelperFactory, jsize_StoreTagWorkFlowHelperFactory)
	_ = this
	StoreTagWorkFlowHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreTagWorkFlowHelperFactory__m_getInstance_2__pOO(this int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(StoreTagWorkFlowHelperFactory__uget_FACTORYNAME(this), StoreTagWorkFlowHelperFactory__uget_CLASSNAME(this), l_propertiesHashMap, l_pageContext)
	return 0
	return 0
}
var jls_04ef1d1eeb19 int64 = 0
var jls_bfd5ea370d5c int64 = 0

