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
// jclass OrderHelperFactory extends Object implements TagHelperFactoryInterface
var OrderHelperFactory__sinit int64 = 0
var OrderHelperFactory__sv_CLASSNAME int64 = 0
func OrderHelperFactory__sget_CLASSNAME() int64 {
	OrderHelperFactory__clinit()
	return OrderHelperFactory__sv_CLASSNAME
	return 0
}
func OrderHelperFactory__sset_CLASSNAME(v int64) int64 {
	OrderHelperFactory__clinit()
	OrderHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var OrderHelperFactory__sv_FACTORYNAME int64 = 0
func OrderHelperFactory__sget_FACTORYNAME() int64 {
	OrderHelperFactory__clinit()
	return OrderHelperFactory__sv_FACTORYNAME
	return 0
}
func OrderHelperFactory__sset_FACTORYNAME(v int64) int64 {
	OrderHelperFactory__clinit()
	OrderHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func OrderHelperFactory__clinit() int64 {
	if (OrderHelperFactory__sinit != 0) {
		return 0
	}
	OrderHelperFactory__sinit = 1
	Object__clinit()
	OrderHelperFactory__sv_CLASSNAME = jr_literal(&jls_1aef03b0f705, "admin.taghelpers.OrderHelper")
	OrderHelperFactory__sv_FACTORYNAME = jr_literal(&jls_4bedf400ff88, "OrderHelperFactory")
	return 0
	return 0
}
func OrderHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func OrderHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	OrderHelperFactory__initFields(this)
	return 0
	return 0
}
func OrderHelperFactory__new_0() int64 {
	OrderHelperFactory__clinit()
	var this int64 = jnew(jcid_OrderHelperFactory, jsize_OrderHelperFactory)
	_ = this
	OrderHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OrderHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(OrderHelperFactory__uget_FACTORYNAME(this), OrderHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_1aef03b0f705 int64 = 0
var jls_4bedf400ff88 int64 = 0

