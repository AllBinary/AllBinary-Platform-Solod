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
// jclass OrderHistoryHelperFactory extends Object implements TagHelperFactoryInterface
var OrderHistoryHelperFactory__sinit int64 = 0
var OrderHistoryHelperFactory__sv_CLASSNAME int64 = 0
func OrderHistoryHelperFactory__sget_CLASSNAME() int64 {
	OrderHistoryHelperFactory__clinit()
	return OrderHistoryHelperFactory__sv_CLASSNAME
	return 0
}
func OrderHistoryHelperFactory__sset_CLASSNAME(v int64) int64 {
	OrderHistoryHelperFactory__clinit()
	OrderHistoryHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var OrderHistoryHelperFactory__sv_FACTORYNAME int64 = 0
func OrderHistoryHelperFactory__sget_FACTORYNAME() int64 {
	OrderHistoryHelperFactory__clinit()
	return OrderHistoryHelperFactory__sv_FACTORYNAME
	return 0
}
func OrderHistoryHelperFactory__sset_FACTORYNAME(v int64) int64 {
	OrderHistoryHelperFactory__clinit()
	OrderHistoryHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func OrderHistoryHelperFactory__clinit() int64 {
	if (OrderHistoryHelperFactory__sinit != 0) {
		return 0
	}
	OrderHistoryHelperFactory__sinit = 1
	Object__clinit()
	OrderHistoryHelperFactory__sv_CLASSNAME = jr_literal(&jls_a315189344ed, "admin.taghelpers.OrderHistoryHelper")
	OrderHistoryHelperFactory__sv_FACTORYNAME = jr_literal(&jls_3366f6f02fc1, "OrderHistoryHelperFactory")
	return 0
	return 0
}
func OrderHistoryHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func OrderHistoryHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	OrderHistoryHelperFactory__initFields(this)
	return 0
	return 0
}
func OrderHistoryHelperFactory__new_0() int64 {
	OrderHistoryHelperFactory__clinit()
	var this int64 = jnew(jcid_OrderHistoryHelperFactory, jsize_OrderHistoryHelperFactory)
	_ = this
	OrderHistoryHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OrderHistoryHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(OrderHistoryHelperFactory__uget_FACTORYNAME(this), OrderHistoryHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_a315189344ed int64 = 0
var jls_3366f6f02fc1 int64 = 0

