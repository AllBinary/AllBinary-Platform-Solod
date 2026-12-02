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
// jclass WorkFlowRequestHelperFactory extends Object implements TagHelperFactoryInterface
var WorkFlowRequestHelperFactory__sinit int64 = 0
var WorkFlowRequestHelperFactory__sv_CLASSNAME int64 = 0
func WorkFlowRequestHelperFactory__sget_CLASSNAME() int64 {
	WorkFlowRequestHelperFactory__clinit()
	return WorkFlowRequestHelperFactory__sv_CLASSNAME
	return 0
}
func WorkFlowRequestHelperFactory__sset_CLASSNAME(v int64) int64 {
	WorkFlowRequestHelperFactory__clinit()
	WorkFlowRequestHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var WorkFlowRequestHelperFactory__sv_FACTORYNAME int64 = 0
func WorkFlowRequestHelperFactory__sget_FACTORYNAME() int64 {
	WorkFlowRequestHelperFactory__clinit()
	return WorkFlowRequestHelperFactory__sv_FACTORYNAME
	return 0
}
func WorkFlowRequestHelperFactory__sset_FACTORYNAME(v int64) int64 {
	WorkFlowRequestHelperFactory__clinit()
	WorkFlowRequestHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func WorkFlowRequestHelperFactory__clinit() int64 {
	if (WorkFlowRequestHelperFactory__sinit != 0) {
		return 0
	}
	WorkFlowRequestHelperFactory__sinit = 1
	Object__clinit()
	WorkFlowRequestHelperFactory__sv_CLASSNAME = jr_literal(&jls_799cbcaf1fea, "admin.taghelpers.WorkFlowHelper")
	WorkFlowRequestHelperFactory__sv_FACTORYNAME = jr_literal(&jls_e9223b593521, "WorkFlowHelperFactory")
	return 0
	return 0
}
func WorkFlowRequestHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func WorkFlowRequestHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	WorkFlowRequestHelperFactory__initFields(this)
	return 0
	return 0
}
func WorkFlowRequestHelperFactory__new_0() int64 {
	WorkFlowRequestHelperFactory__clinit()
	var this int64 = jnew(jcid_WorkFlowRequestHelperFactory, jsize_WorkFlowRequestHelperFactory)
	_ = this
	WorkFlowRequestHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func WorkFlowRequestHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(WorkFlowRequestHelperFactory__uget_FACTORYNAME(this), WorkFlowRequestHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_799cbcaf1fea int64 = 0
var jls_e9223b593521 int64 = 0

