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
// jclass OrderItemsHelperFactory extends Object implements TagHelperFactoryInterface
var OrderItemsHelperFactory__sinit int64 = 0
var OrderItemsHelperFactory__sv_CLASSNAME int64 = 0
func OrderItemsHelperFactory__sget_CLASSNAME() int64 {
	OrderItemsHelperFactory__clinit()
	return OrderItemsHelperFactory__sv_CLASSNAME
	return 0
}
func OrderItemsHelperFactory__sset_CLASSNAME(v int64) int64 {
	OrderItemsHelperFactory__clinit()
	OrderItemsHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var OrderItemsHelperFactory__sv_FACTORYNAME int64 = 0
func OrderItemsHelperFactory__sget_FACTORYNAME() int64 {
	OrderItemsHelperFactory__clinit()
	return OrderItemsHelperFactory__sv_FACTORYNAME
	return 0
}
func OrderItemsHelperFactory__sset_FACTORYNAME(v int64) int64 {
	OrderItemsHelperFactory__clinit()
	OrderItemsHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func OrderItemsHelperFactory__clinit() int64 {
	if (OrderItemsHelperFactory__sinit != 0) {
		return 0
	}
	OrderItemsHelperFactory__sinit = 1
	Object__clinit()
	OrderItemsHelperFactory__sv_CLASSNAME = jr_literal(&jls_9b34504ac4c6, "admin.taghelpers.OrderItemsHelper")
	OrderItemsHelperFactory__sv_FACTORYNAME = jr_literal(&jls_a8130a32479a, "OrderItemsHelperFactory")
	return 0
	return 0
}
func OrderItemsHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func OrderItemsHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	OrderItemsHelperFactory__initFields(this)
	return 0
	return 0
}
func OrderItemsHelperFactory__new_0() int64 {
	OrderItemsHelperFactory__clinit()
	var this int64 = jnew(jcid_OrderItemsHelperFactory, jsize_OrderItemsHelperFactory)
	_ = this
	OrderItemsHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OrderItemsHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(OrderItemsHelperFactory__uget_FACTORYNAME(this), OrderItemsHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_9b34504ac4c6 int64 = 0
var jls_a8130a32479a int64 = 0

