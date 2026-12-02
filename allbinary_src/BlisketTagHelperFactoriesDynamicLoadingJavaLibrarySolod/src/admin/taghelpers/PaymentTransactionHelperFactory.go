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
// jclass PaymentTransactionHelperFactory extends Object implements TagHelperFactoryInterface
var PaymentTransactionHelperFactory__sinit int64 = 0
var PaymentTransactionHelperFactory__sv_CLASSNAME int64 = 0
func PaymentTransactionHelperFactory__sget_CLASSNAME() int64 {
	PaymentTransactionHelperFactory__clinit()
	return PaymentTransactionHelperFactory__sv_CLASSNAME
	return 0
}
func PaymentTransactionHelperFactory__sset_CLASSNAME(v int64) int64 {
	PaymentTransactionHelperFactory__clinit()
	PaymentTransactionHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var PaymentTransactionHelperFactory__sv_FACTORYNAME int64 = 0
func PaymentTransactionHelperFactory__sget_FACTORYNAME() int64 {
	PaymentTransactionHelperFactory__clinit()
	return PaymentTransactionHelperFactory__sv_FACTORYNAME
	return 0
}
func PaymentTransactionHelperFactory__sset_FACTORYNAME(v int64) int64 {
	PaymentTransactionHelperFactory__clinit()
	PaymentTransactionHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func PaymentTransactionHelperFactory__clinit() int64 {
	if (PaymentTransactionHelperFactory__sinit != 0) {
		return 0
	}
	PaymentTransactionHelperFactory__sinit = 1
	Object__clinit()
	PaymentTransactionHelperFactory__sv_CLASSNAME = jr_literal(&jls_c823be8d0acc, "admin.taghelpers.PaymentTransactionHelper")
	PaymentTransactionHelperFactory__sv_FACTORYNAME = jr_literal(&jls_1f61f547f0b7, "PaymentTransactionFactory")
	return 0
	return 0
}
func PaymentTransactionHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func PaymentTransactionHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionHelperFactory__initFields(this)
	return 0
	return 0
}
func PaymentTransactionHelperFactory__new_0() int64 {
	PaymentTransactionHelperFactory__clinit()
	var this int64 = jnew(jcid_PaymentTransactionHelperFactory, jsize_PaymentTransactionHelperFactory)
	_ = this
	PaymentTransactionHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentTransactionHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(PaymentTransactionHelperFactory__uget_FACTORYNAME(this), PaymentTransactionHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_c823be8d0acc int64 = 0
var jls_1f61f547f0b7 int64 = 0

