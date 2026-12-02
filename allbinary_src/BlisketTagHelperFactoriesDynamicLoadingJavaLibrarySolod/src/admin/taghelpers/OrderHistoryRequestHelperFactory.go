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
// jclass OrderHistoryRequestHelperFactory extends Object implements TagHelperFactoryInterface
var OrderHistoryRequestHelperFactory__sinit int64 = 0
var OrderHistoryRequestHelperFactory__sv_CLASSNAME int64 = 0
func OrderHistoryRequestHelperFactory__sget_CLASSNAME() int64 {
	OrderHistoryRequestHelperFactory__clinit()
	return OrderHistoryRequestHelperFactory__sv_CLASSNAME
	return 0
}
func OrderHistoryRequestHelperFactory__sset_CLASSNAME(v int64) int64 {
	OrderHistoryRequestHelperFactory__clinit()
	OrderHistoryRequestHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var OrderHistoryRequestHelperFactory__sv_FACTORYNAME int64 = 0
func OrderHistoryRequestHelperFactory__sget_FACTORYNAME() int64 {
	OrderHistoryRequestHelperFactory__clinit()
	return OrderHistoryRequestHelperFactory__sv_FACTORYNAME
	return 0
}
func OrderHistoryRequestHelperFactory__sset_FACTORYNAME(v int64) int64 {
	OrderHistoryRequestHelperFactory__clinit()
	OrderHistoryRequestHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func OrderHistoryRequestHelperFactory__clinit() int64 {
	if (OrderHistoryRequestHelperFactory__sinit != 0) {
		return 0
	}
	OrderHistoryRequestHelperFactory__sinit = 1
	Object__clinit()
	OrderHistoryRequestHelperFactory__sv_CLASSNAME = jr_literal(&jls_978c64b5c3c5, "admin.taghelpers.OrderHistoryRequestHelper")
	OrderHistoryRequestHelperFactory__sv_FACTORYNAME = jr_literal(&jls_e5c7df70d67d, "OrderHistoryRequestHelperFactory")
	return 0
	return 0
}
func OrderHistoryRequestHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func OrderHistoryRequestHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	OrderHistoryRequestHelperFactory__initFields(this)
	return 0
	return 0
}
func OrderHistoryRequestHelperFactory__new_0() int64 {
	OrderHistoryRequestHelperFactory__clinit()
	var this int64 = jnew(jcid_OrderHistoryRequestHelperFactory, jsize_OrderHistoryRequestHelperFactory)
	_ = this
	OrderHistoryRequestHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OrderHistoryRequestHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(OrderHistoryRequestHelperFactory__uget_FACTORYNAME(this), OrderHistoryRequestHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_978c64b5c3c5 int64 = 0
var jls_e5c7df70d67d int64 = 0

