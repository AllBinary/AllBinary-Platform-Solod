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
// jclass PaymentTransactionResultHelperFactory extends Object implements TagHelperFactoryInterface
var PaymentTransactionResultHelperFactory__sinit int64 = 0
var PaymentTransactionResultHelperFactory__sv_CLASSNAME int64 = 0
func PaymentTransactionResultHelperFactory__sget_CLASSNAME() int64 {
	PaymentTransactionResultHelperFactory__clinit()
	return PaymentTransactionResultHelperFactory__sv_CLASSNAME
	return 0
}
func PaymentTransactionResultHelperFactory__sset_CLASSNAME(v int64) int64 {
	PaymentTransactionResultHelperFactory__clinit()
	PaymentTransactionResultHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var PaymentTransactionResultHelperFactory__sv_FACTORYNAME int64 = 0
func PaymentTransactionResultHelperFactory__sget_FACTORYNAME() int64 {
	PaymentTransactionResultHelperFactory__clinit()
	return PaymentTransactionResultHelperFactory__sv_FACTORYNAME
	return 0
}
func PaymentTransactionResultHelperFactory__sset_FACTORYNAME(v int64) int64 {
	PaymentTransactionResultHelperFactory__clinit()
	PaymentTransactionResultHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func PaymentTransactionResultHelperFactory__clinit() int64 {
	if (PaymentTransactionResultHelperFactory__sinit != 0) {
		return 0
	}
	PaymentTransactionResultHelperFactory__sinit = 1
	Object__clinit()
	PaymentTransactionResultHelperFactory__sv_CLASSNAME = jr_literal(&jls_b88d19cbc514, "admin.taghelpers.PaymentTransactionResultHelper")
	PaymentTransactionResultHelperFactory__sv_FACTORYNAME = jr_literal(&jls_30a38df6eee9, "PaymentTransactionResultFactory")
	return 0
	return 0
}
func PaymentTransactionResultHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func PaymentTransactionResultHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionResultHelperFactory__initFields(this)
	return 0
	return 0
}
func PaymentTransactionResultHelperFactory__new_0() int64 {
	PaymentTransactionResultHelperFactory__clinit()
	var this int64 = jnew(jcid_PaymentTransactionResultHelperFactory, jsize_PaymentTransactionResultHelperFactory)
	_ = this
	PaymentTransactionResultHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentTransactionResultHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(PaymentTransactionResultHelperFactory__uget_FACTORYNAME(this), PaymentTransactionResultHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_b88d19cbc514 int64 = 0
var jls_30a38df6eee9 int64 = 0

