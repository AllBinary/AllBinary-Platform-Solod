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
// jclass PaymentHelperFactory extends Object implements TagHelperFactoryInterface
var PaymentHelperFactory__sinit int64 = 0
var PaymentHelperFactory__sv_CLASSNAME int64 = 0
func PaymentHelperFactory__sget_CLASSNAME() int64 {
	PaymentHelperFactory__clinit()
	return PaymentHelperFactory__sv_CLASSNAME
	return 0
}
func PaymentHelperFactory__sset_CLASSNAME(v int64) int64 {
	PaymentHelperFactory__clinit()
	PaymentHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var PaymentHelperFactory__sv_FACTORYNAME int64 = 0
func PaymentHelperFactory__sget_FACTORYNAME() int64 {
	PaymentHelperFactory__clinit()
	return PaymentHelperFactory__sv_FACTORYNAME
	return 0
}
func PaymentHelperFactory__sset_FACTORYNAME(v int64) int64 {
	PaymentHelperFactory__clinit()
	PaymentHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func PaymentHelperFactory__clinit() int64 {
	if (PaymentHelperFactory__sinit != 0) {
		return 0
	}
	PaymentHelperFactory__sinit = 1
	Object__clinit()
	PaymentHelperFactory__sv_CLASSNAME = jr_literal(&jls_cf2052f6e012, "admin.taghelpers.PaymentHelper")
	PaymentHelperFactory__sv_FACTORYNAME = jr_literal(&jls_44de59feb92d, "PaymentHelperFactory")
	return 0
	return 0
}
func PaymentHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func PaymentHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PaymentHelperFactory__initFields(this)
	return 0
	return 0
}
func PaymentHelperFactory__new_0() int64 {
	PaymentHelperFactory__clinit()
	var this int64 = jnew(jcid_PaymentHelperFactory, jsize_PaymentHelperFactory)
	_ = this
	PaymentHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(PaymentHelperFactory__uget_FACTORYNAME(this), PaymentHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_cf2052f6e012 int64 = 0
var jls_44de59feb92d int64 = 0

