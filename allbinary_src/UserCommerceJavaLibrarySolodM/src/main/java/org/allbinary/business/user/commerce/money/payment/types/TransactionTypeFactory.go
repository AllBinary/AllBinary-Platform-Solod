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
// jclass TransactionTypeFactory extends Object
// jfield TransactionTypeFactory SALE CREDIT AUTHORIZATION DELAYEDCAPTURE VOID INQUIRY
var TransactionTypeFactory__sinit int64 = 0
var TransactionTypeFactory__sv_instance int64 = 0
func TransactionTypeFactory__sget_instance() int64 {
	TransactionTypeFactory__clinit()
	return TransactionTypeFactory__sv_instance
	return 0
}
func TransactionTypeFactory__sset_instance(v int64) int64 {
	TransactionTypeFactory__clinit()
	TransactionTypeFactory__sv_instance = v
	return v
	return 0
}
func TransactionTypeFactory__clinit() int64 {
	if (TransactionTypeFactory__sinit != 0) {
		return 0
	}
	TransactionTypeFactory__sinit = 1
	Object__clinit()
	TransactionTypeFactory__sv_instance = TransactionTypeFactory__new_0()
	return 0
	return 0
}
func TransactionTypeFactory__initFields(this int64) int64 {
	TransactionTypeFactory__uset_SALE(this, TransactionType__new_1(jr_literal(&jls_030911dad5cf, "Sale")))
	if (jexc != 0) {
		return 0
	}
	TransactionTypeFactory__uset_CREDIT(this, TransactionType__new_1(jr_literal(&jls_74bcb2f74737, "Credit")))
	if (jexc != 0) {
		return 0
	}
	TransactionTypeFactory__uset_AUTHORIZATION(this, TransactionType__new_1(jr_literal(&jls_79dc52537a34, "Authorization")))
	if (jexc != 0) {
		return 0
	}
	TransactionTypeFactory__uset_DELAYEDCAPTURE(this, TransactionType__new_1(jr_literal(&jls_f28eed689f4e, "Delayed Capture")))
	if (jexc != 0) {
		return 0
	}
	TransactionTypeFactory__uset_VOID(this, TransactionType__new_1(jr_literal(&jls_f206e2b87d9d, "Void")))
	if (jexc != 0) {
		return 0
	}
	TransactionTypeFactory__uset_INQUIRY(this, TransactionType__new_1(jr_literal(&jls_fb7eb0b94bee, "Inquiry")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransactionTypeFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return TransactionTypeFactory__initFields(this)
	return 0
}
func TransactionTypeFactory__new_0() int64 {
	TransactionTypeFactory__clinit()
	var this int64 = jnew(jcid_TransactionTypeFactory, jsize_TransactionTypeFactory)
	_ = this
	TransactionTypeFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransactionTypeFactory__s_getInstance_0() int64 {
	TransactionTypeFactory__clinit()
	return TransactionTypeFactory__sget_instance()
	return 0
	return 0
}
var jls_030911dad5cf int64 = 0
var jls_74bcb2f74737 int64 = 0
var jls_79dc52537a34 int64 = 0
var jls_f28eed689f4e int64 = 0
var jls_f206e2b87d9d int64 = 0
var jls_fb7eb0b94bee int64 = 0

