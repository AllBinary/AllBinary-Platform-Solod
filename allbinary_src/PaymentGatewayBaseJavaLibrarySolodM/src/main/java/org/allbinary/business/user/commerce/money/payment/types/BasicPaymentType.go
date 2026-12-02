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
// jpackage org.allbinary.business.user.commerce.money.payment.types
// jclass BasicPaymentType extends Object
// jfield BasicPaymentType name value paymentGatewayInterfaceFactoryInterface paymentGatewayDomNodeFactoryInterface
var BasicPaymentType__sinit int64 = 0
func BasicPaymentType__clinit() int64 {
	if (BasicPaymentType__sinit != 0) {
		return 0
	}
	BasicPaymentType__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func BasicPaymentType__initFields(this int64) int64 {
	return 0
	return 0
}
func BasicPaymentType__init_1(this int64, p_paymentMethod int64) int64 {
	var l_paymentMethod int64 = p_paymentMethod
	_ = l_paymentMethod
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicPaymentType__initFields(this)
	jm_init_1__hS(this, l_paymentMethod)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicPaymentType__new_1(p_paymentMethod int64) int64 {
	BasicPaymentType__clinit()
	var this int64 = jnew(jcid_BasicPaymentType, jsize_BasicPaymentType)
	_ = this
	BasicPaymentType__init_1(this, p_paymentMethod)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicPaymentType__init_3(this int64, p_paymentMethod int64, p_paymentGatewayInterfaceFactoryInterface int64, p_paymentGatewayDomNodeFactoryInterface int64) int64 {
	var l_paymentMethod int64 = p_paymentMethod
	_ = l_paymentMethod
	var l_paymentGatewayInterfaceFactoryInterface int64 = p_paymentGatewayInterfaceFactoryInterface
	_ = l_paymentGatewayInterfaceFactoryInterface
	var l_paymentGatewayDomNodeFactoryInterface int64 = p_paymentGatewayDomNodeFactoryInterface
	_ = l_paymentGatewayDomNodeFactoryInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicPaymentType__initFields(this)
	jm_init_1__hS(this, l_paymentMethod)
	if (jexc != 0) {
		return 0
	}
	BasicPaymentType__uset_paymentGatewayInterfaceFactoryInterface(this, l_paymentGatewayInterfaceFactoryInterface)
	BasicPaymentType__uset_paymentGatewayDomNodeFactoryInterface(this, l_paymentGatewayDomNodeFactoryInterface)
	return 0
	return 0
}
func BasicPaymentType__new_3(p_paymentMethod int64, p_paymentGatewayInterfaceFactoryInterface int64, p_paymentGatewayDomNodeFactoryInterface int64) int64 {
	BasicPaymentType__clinit()
	var this int64 = jnew(jcid_BasicPaymentType, jsize_BasicPaymentType)
	_ = this
	BasicPaymentType__init_3(this, p_paymentMethod, p_paymentGatewayInterfaceFactoryInterface, p_paymentGatewayDomNodeFactoryInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicPaymentType__m_init_1__pS(this int64, p_paymentMethod int64) int64 {
	var l_paymentMethod int64 = p_paymentMethod
	_ = l_paymentMethod
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	var l_UNDERSCORE int64 = jr_literal(&jls_25d24bba75a0, "_")
	_ = l_UNDERSCORE
	jm_put_2__hSS(l_hashMap, jgetf_SPACE(CommonSeps__s_getInstance_0()), l_UNDERSCORE)
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_EXTENSION_SEP(AbPathData__s_getInstance_0()), l_UNDERSCORE)
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jr_literal(&jls_aaaff090d801, "-"), l_UNDERSCORE)
	if (jexc != 0) {
		return 0
	}
	var l_replace int64 = Replace__new_1(l_hashMap)
	_ = l_replace
	if (jexc != 0) {
		return 0
	}
	BasicPaymentType__uset_name(this, jm_all_1__hS(l_replace, l_paymentMethod))
	if (jexc != 0) {
		return 0
	}
	BasicPaymentType__uset_value(this, l_paymentMethod)
	jm_add_1__hO(BasicPaymentTypeUtil__s_getInstance_0(), this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicPaymentType__m_getName_0(this int64) int64 {
	return BasicPaymentType__uget_name(this)
	return 0
	return 0
}
func BasicPaymentType__m_getValue_0(this int64) int64 {
	return BasicPaymentType__uget_value(this)
	return 0
	return 0
}
func BasicPaymentType__m_getPaymentGatewayInterfaceFactoryInterface_0(this int64) int64 {
	if jt(jb((BasicPaymentType__uget_paymentGatewayInterfaceFactoryInterface(this) == 0))) {
		jthrow(Exception__new_1(jr_literal(&jls_891af57cb354, "PaymentGatewayInterfaceFactoryInterface is Null")))
		if (jexc != 0) {
			return 0
		}
	}
	return BasicPaymentType__uget_paymentGatewayInterfaceFactoryInterface(this)
	return 0
	return 0
}
func BasicPaymentType__m_getPaymentGatewayDomNodeFactoryInterface_0(this int64) int64 {
	if jt(jb((BasicPaymentType__uget_paymentGatewayDomNodeFactoryInterface(this) == 0))) {
		jthrow(Exception__new_1(jr_literal(&jls_8b07d1194b0e, "PaymentGatewayDomNodeFactoryInterface is Null")))
		if (jexc != 0) {
			return 0
		}
	}
	return BasicPaymentType__uget_paymentGatewayDomNodeFactoryInterface(this)
	return 0
	return 0
}
func BasicPaymentType__m_getKey_0(this int64) int64 {
	return jm_getName_0(this)
	return 0
	return 0
}
func BasicPaymentType__m_toVector_0(this int64) int64 {
	var l_vector int64 = BasicArrayListD__new_0()
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_vector, BasicPaymentType__uget_name(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_vector, BasicPaymentType__uget_value(this))
	if (jexc != 0) {
		return 0
	}
	return l_vector
	return 0
	return 0
}
func BasicPaymentType__m_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jm_toString_0(PaymentGatewayData__sget_NAME()), BasicPaymentType__uget_name(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jm_toString_0(PaymentGatewayData__sget_VALUE()), BasicPaymentType__uget_value(this))
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func BasicPaymentType__m_toString_0(this int64) int64 {
	return BasicPaymentType__uget_name(this)
	return 0
	return 0
}
var jls_25d24bba75a0 int64 = 0
var jls_aaaff090d801 int64 = 0
var jls_891af57cb354 int64 = 0
var jls_8b07d1194b0e int64 = 0

