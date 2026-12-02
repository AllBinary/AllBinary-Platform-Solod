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
// jpackage admin.taghelpers
// jclass WorkFlowHelperFactory extends Object implements TagHelperFactoryInterface
var WorkFlowHelperFactory__sinit int64 = 0
var WorkFlowHelperFactory__sv_CLASSNAME int64 = 0
func WorkFlowHelperFactory__sget_CLASSNAME() int64 {
	WorkFlowHelperFactory__clinit()
	return WorkFlowHelperFactory__sv_CLASSNAME
	return 0
}
func WorkFlowHelperFactory__sset_CLASSNAME(v int64) int64 {
	WorkFlowHelperFactory__clinit()
	WorkFlowHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var WorkFlowHelperFactory__sv_FACTORYNAME int64 = 0
func WorkFlowHelperFactory__sget_FACTORYNAME() int64 {
	WorkFlowHelperFactory__clinit()
	return WorkFlowHelperFactory__sv_FACTORYNAME
	return 0
}
func WorkFlowHelperFactory__sset_FACTORYNAME(v int64) int64 {
	WorkFlowHelperFactory__clinit()
	WorkFlowHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func WorkFlowHelperFactory__clinit() int64 {
	if (WorkFlowHelperFactory__sinit != 0) {
		return 0
	}
	WorkFlowHelperFactory__sinit = 1
	Object__clinit()
	WorkFlowHelperFactory__sv_CLASSNAME = jr_literal(&jls_799cbcaf1fea, "admin.taghelpers.WorkFlowHelper")
	WorkFlowHelperFactory__sv_FACTORYNAME = jr_literal(&jls_e9223b593521, "WorkFlowHelperFactory")
	return 0
	return 0
}
func WorkFlowHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func WorkFlowHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	WorkFlowHelperFactory__initFields(this)
	return 0
	return 0
}
func WorkFlowHelperFactory__new_0() int64 {
	WorkFlowHelperFactory__clinit()
	var this int64 = jnew(jcid_WorkFlowHelperFactory, jsize_WorkFlowHelperFactory)
	_ = this
	WorkFlowHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func WorkFlowHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(WorkFlowHelperFactory__uget_FACTORYNAME(this), WorkFlowHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_799cbcaf1fea int64 = 0
var jls_e9223b593521 int64 = 0

