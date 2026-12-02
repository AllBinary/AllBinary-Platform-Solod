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
// jpackage org.allbinary.business.user.commerce.money.payment.transaction
// jclass PaymentTransactionData extends Object
var PaymentTransactionData__sinit int64 = 0
var PaymentTransactionData__sv_NAME int64 = 0
func PaymentTransactionData__sget_NAME() int64 {
	PaymentTransactionData__clinit()
	return PaymentTransactionData__sv_NAME
	return 0
}
func PaymentTransactionData__sset_NAME(v int64) int64 {
	PaymentTransactionData__clinit()
	PaymentTransactionData__sv_NAME = v
	return v
	return 0
}
func PaymentTransactionData__clinit() int64 {
	if (PaymentTransactionData__sinit != 0) {
		return 0
	}
	PaymentTransactionData__sinit = 1
	Object__clinit()
	PaymentTransactionData__sv_NAME = jr_literal(&jls_a8b4054195f1, "PAYMENTTRANSACTION_NAME")
	return 0
	return 0
}
func PaymentTransactionData__initFields(this int64) int64 {
	return 0
	return 0
}
func PaymentTransactionData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PaymentTransactionData__initFields(this)
	return 0
	return 0
}
func PaymentTransactionData__new_0() int64 {
	PaymentTransactionData__clinit()
	var this int64 = jnew(jcid_PaymentTransactionData, jsize_PaymentTransactionData)
	_ = this
	PaymentTransactionData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_a8b4054195f1 int64 = 0

