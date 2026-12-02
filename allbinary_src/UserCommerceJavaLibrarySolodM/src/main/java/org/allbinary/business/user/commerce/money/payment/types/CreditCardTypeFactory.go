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
// jclass CreditCardTypeFactory extends Object
// jfield CreditCardTypeFactory VISA MASTERCARD DISCOVER AMERICANEXPRESS
var CreditCardTypeFactory__sinit int64 = 0
var CreditCardTypeFactory__sv_instance int64 = 0
func CreditCardTypeFactory__sget_instance() int64 {
	CreditCardTypeFactory__clinit()
	return CreditCardTypeFactory__sv_instance
	return 0
}
func CreditCardTypeFactory__sset_instance(v int64) int64 {
	CreditCardTypeFactory__clinit()
	CreditCardTypeFactory__sv_instance = v
	return v
	return 0
}
func CreditCardTypeFactory__clinit() int64 {
	if (CreditCardTypeFactory__sinit != 0) {
		return 0
	}
	CreditCardTypeFactory__sinit = 1
	Object__clinit()
	CreditCardTypeFactory__sv_instance = CreditCardTypeFactory__new_0()
	return 0
	return 0
}
func CreditCardTypeFactory__initFields(this int64) int64 {
	CreditCardTypeFactory__uset_VISA(this, CreditCardType__new_1(jr_literal(&jls_9c192e9637ee, "Visa")))
	if (jexc != 0) {
		return 0
	}
	CreditCardTypeFactory__uset_MASTERCARD(this, CreditCardType__new_1(jr_literal(&jls_d0e8dc1d8d06, "MasterCard")))
	if (jexc != 0) {
		return 0
	}
	CreditCardTypeFactory__uset_DISCOVER(this, CreditCardType__new_1(jr_literal(&jls_8f568a4b1ec1, "Discover")))
	if (jexc != 0) {
		return 0
	}
	CreditCardTypeFactory__uset_AMERICANEXPRESS(this, CreditCardType__new_1(jr_literal(&jls_6df6810af089, "AMX")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CreditCardTypeFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return CreditCardTypeFactory__initFields(this)
	return 0
}
func CreditCardTypeFactory__new_0() int64 {
	CreditCardTypeFactory__clinit()
	var this int64 = jnew(jcid_CreditCardTypeFactory, jsize_CreditCardTypeFactory)
	_ = this
	CreditCardTypeFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CreditCardTypeFactory__s_getInstance_0() int64 {
	CreditCardTypeFactory__clinit()
	return CreditCardTypeFactory__sget_instance()
	return 0
	return 0
}
var jls_9c192e9637ee int64 = 0
var jls_d0e8dc1d8d06 int64 = 0
var jls_8f568a4b1ec1 int64 = 0
var jls_6df6810af089 int64 = 0

