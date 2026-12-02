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
// jpackage org.allbinary.business.user.commerce.money.payment
// jclass PaymentException extends Exception
var PaymentException__sinit int64 = 0
func PaymentException__clinit() int64 {
	if (PaymentException__sinit != 0) {
		return 0
	}
	PaymentException__sinit = 1
	Exception__clinit()
	return 0
	return 0
}
func PaymentException__initFields(this int64) int64 {
	return 0
	return 0
}
func PaymentException__init_1(this int64, p_error int64) int64 {
	var l_error int64 = p_error
	_ = l_error
	Exception__init_1(this, l_error)
	if (jexc != 0) {
		return 0
	}
	PaymentException__initFields(this)
	return 0
	return 0
}
func PaymentException__new_1(p_error int64) int64 {
	PaymentException__clinit()
	var this int64 = jnew(jcid_PaymentException, jsize_PaymentException)
	_ = this
	PaymentException__init_1(this, p_error)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}

