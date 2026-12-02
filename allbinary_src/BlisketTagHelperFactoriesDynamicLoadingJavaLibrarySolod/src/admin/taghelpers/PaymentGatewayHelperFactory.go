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
// jclass PaymentGatewayHelperFactory extends Object implements TagHelperFactoryInterface
var PaymentGatewayHelperFactory__sinit int64 = 0
var PaymentGatewayHelperFactory__sv_CLASSNAME int64 = 0
func PaymentGatewayHelperFactory__sget_CLASSNAME() int64 {
	PaymentGatewayHelperFactory__clinit()
	return PaymentGatewayHelperFactory__sv_CLASSNAME
	return 0
}
func PaymentGatewayHelperFactory__sset_CLASSNAME(v int64) int64 {
	PaymentGatewayHelperFactory__clinit()
	PaymentGatewayHelperFactory__sv_CLASSNAME = v
	return v
	return 0
}
var PaymentGatewayHelperFactory__sv_FACTORYNAME int64 = 0
func PaymentGatewayHelperFactory__sget_FACTORYNAME() int64 {
	PaymentGatewayHelperFactory__clinit()
	return PaymentGatewayHelperFactory__sv_FACTORYNAME
	return 0
}
func PaymentGatewayHelperFactory__sset_FACTORYNAME(v int64) int64 {
	PaymentGatewayHelperFactory__clinit()
	PaymentGatewayHelperFactory__sv_FACTORYNAME = v
	return v
	return 0
}
func PaymentGatewayHelperFactory__clinit() int64 {
	if (PaymentGatewayHelperFactory__sinit != 0) {
		return 0
	}
	PaymentGatewayHelperFactory__sinit = 1
	Object__clinit()
	PaymentGatewayHelperFactory__sv_CLASSNAME = jr_literal(&jls_17916652b090, "admin.taghelpers.PaymentGatewayHelper")
	PaymentGatewayHelperFactory__sv_FACTORYNAME = jr_literal(&jls_1be32e1f6a61, "PaymentGatewayFactory")
	return 0
	return 0
}
func PaymentGatewayHelperFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func PaymentGatewayHelperFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PaymentGatewayHelperFactory__initFields(this)
	return 0
	return 0
}
func PaymentGatewayHelperFactory__new_0() int64 {
	PaymentGatewayHelperFactory__clinit()
	var this int64 = jnew(jcid_PaymentGatewayHelperFactory, jsize_PaymentGatewayHelperFactory)
	_ = this
	PaymentGatewayHelperFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PaymentGatewayHelperFactory__m_getInstance_2__pOO(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	return HelperFactory__s_getInstance_4__hSSOO(PaymentGatewayHelperFactory__uget_FACTORYNAME(this), PaymentGatewayHelperFactory__uget_CLASSNAME(this), l_hashMap, l_pageContext)
	return 0
	return 0
}
var jls_17916652b090 int64 = 0
var jls_1be32e1f6a61 int64 = 0

