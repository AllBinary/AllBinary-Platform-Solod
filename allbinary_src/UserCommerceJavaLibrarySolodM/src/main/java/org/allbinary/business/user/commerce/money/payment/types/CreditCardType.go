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
// jclass CreditCardType extends Object
// jfield CreditCardType name
var CreditCardType__sinit int64 = 0
var CreditCardType__sv_MAXLEN int64 = 0
func CreditCardType__sget_MAXLEN() int64 {
	CreditCardType__clinit()
	return CreditCardType__sv_MAXLEN
	return 0
}
func CreditCardType__sset_MAXLEN(v int64) int64 {
	CreditCardType__clinit()
	CreditCardType__sv_MAXLEN = v
	return v
	return 0
}
func CreditCardType__clinit() int64 {
	if (CreditCardType__sinit != 0) {
		return 0
	}
	CreditCardType__sinit = 1
	Object__clinit()
	CreditCardType__sv_MAXLEN = 19
	return 0
	return 0
}
func CreditCardType__initFields(this int64) int64 {
	return 0
	return 0
}
func CreditCardType__init_1(this int64, p_cardType int64) int64 {
	var l_cardType int64 = p_cardType
	_ = l_cardType
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CreditCardType__initFields(this)
	CreditCardType__uset_name(this, l_cardType)
	return 0
	return 0
}
func CreditCardType__new_1(p_cardType int64) int64 {
	CreditCardType__clinit()
	var this int64 = jnew(jcid_CreditCardType, jsize_CreditCardType)
	_ = this
	CreditCardType__init_1(this, p_cardType)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CreditCardType__m_toString_0(this int64) int64 {
	return CreditCardType__uget_name(this)
	return 0
	return 0
}

