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
// jclass BasicPaymentTypeUtil extends Object
// jfield BasicPaymentTypeUtil paymentTypeVector
var BasicPaymentTypeUtil__sinit int64 = 0
var BasicPaymentTypeUtil__sv_instance int64 = 0
func BasicPaymentTypeUtil__sget_instance() int64 {
	BasicPaymentTypeUtil__clinit()
	return BasicPaymentTypeUtil__sv_instance
	return 0
}
func BasicPaymentTypeUtil__sset_instance(v int64) int64 {
	BasicPaymentTypeUtil__clinit()
	BasicPaymentTypeUtil__sv_instance = v
	return v
	return 0
}
func BasicPaymentTypeUtil__clinit() int64 {
	if (BasicPaymentTypeUtil__sinit != 0) {
		return 0
	}
	BasicPaymentTypeUtil__sinit = 1
	Object__clinit()
	BasicPaymentTypeUtil__sv_instance = BasicPaymentTypeUtil__new_0()
	return 0
	return 0
}
func BasicPaymentTypeUtil__initFields(this int64) int64 {
	BasicPaymentTypeUtil__uset_paymentTypeVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicPaymentTypeUtil__s_getInstance_0() int64 {
	BasicPaymentTypeUtil__clinit()
	return BasicPaymentTypeUtil__sget_instance()
	return 0
	return 0
}
func BasicPaymentTypeUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicPaymentTypeUtil__initFields(this)
	return 0
	return 0
}
func BasicPaymentTypeUtil__new_0() int64 {
	BasicPaymentTypeUtil__clinit()
	var this int64 = jnew(jcid_BasicPaymentTypeUtil, jsize_BasicPaymentTypeUtil)
	_ = this
	BasicPaymentTypeUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicPaymentTypeUtil__m_add_1__pO(this int64, p_paymentType int64) int64 {
	var l_paymentType int64 = p_paymentType
	_ = l_paymentType
	jm_add_1__hO(BasicPaymentTypeUtil__uget_paymentTypeVector(this), l_paymentType)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicPaymentTypeUtil__m_get_1__pS(this int64, p_paymentTypeString int64) int64 {
	var l_paymentTypeString int64 = p_paymentTypeString
	_ = l_paymentTypeString
	var l_size int64 = jm_size_0(BasicPaymentTypeUtil__uget_paymentTypeVector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N67760 bool = true
		_ = jfirst_N67760
		for {
			if (!jfirst_N67760) {
				l_i = ji((l_i + 1))
			}
			jfirst_N67760 = false
			if (!jt(jb((l_i < l_size)))) {
				break
			}
			var l_paymentType int64 = jm_get_1__hI(BasicPaymentTypeUtil__uget_paymentTypeVector(this), l_i)
			_ = l_paymentType
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(jm_getName_0(l_paymentType), l_paymentTypeString) == 0))) {
				return l_paymentType
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	jthrow(Exception__new_1(jr_concat(jr_literal(&jls_3e4d1913e0c1, "Unknown PaymentType: "), l_paymentTypeString)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicPaymentTypeUtil__m_isContain_1__pO(this int64, p_paymentType int64) int64 {
	var l_paymentType int64 = p_paymentType
	_ = l_paymentType
	return jm_contains_1__hO(BasicPaymentTypeUtil__uget_paymentTypeVector(this), l_paymentType)
	return 0
	return 0
}
func BasicPaymentTypeUtil__m_difference_1__pO(this int64, p_a_PaymentTypeVector int64) int64 {
	var l_a_PaymentTypeVector int64 = p_a_PaymentTypeVector
	_ = l_a_PaymentTypeVector
	var l_diff int64 = BasicArrayListD__new_0()
	_ = l_diff
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(BasicPaymentTypeUtil__uget_paymentTypeVector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N68228 bool = true
		_ = jfirst_N68228
		for {
			if (!jfirst_N68228) {
				l_i = ji((l_i + 1))
			}
			jfirst_N68228 = false
			if (!jt(jb((l_i < l_size)))) {
				break
			}
			var l_paymentType int64 = jm_get_1__hI(BasicPaymentTypeUtil__uget_paymentTypeVector(this), l_i)
			_ = l_paymentType
			if (jexc != 0) {
				break
			}
			if jt(jnot(jm_contains_1__hO(l_a_PaymentTypeVector, l_paymentType))) {
				jm_add_1__hO(l_diff, l_paymentType)
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_diff
	return 0
	return 0
}
var jls_3e4d1913e0c1 int64 = 0

