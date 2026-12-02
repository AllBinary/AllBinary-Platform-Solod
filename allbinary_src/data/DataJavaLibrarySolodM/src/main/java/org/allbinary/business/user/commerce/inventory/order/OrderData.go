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
// jpackage org.allbinary.business.user.commerce.inventory.order
// jclass OrderData extends Object
var OrderData__sinit int64 = 0
var OrderData__sv_ORDERS int64 = 0
func OrderData__sget_ORDERS() int64 {
	OrderData__clinit()
	return OrderData__sv_ORDERS
	return 0
}
func OrderData__sset_ORDERS(v int64) int64 {
	OrderData__clinit()
	OrderData__sv_ORDERS = v
	return v
	return 0
}
var OrderData__sv_ORDER int64 = 0
func OrderData__sget_ORDER() int64 {
	OrderData__clinit()
	return OrderData__sv_ORDER
	return 0
}
func OrderData__sset_ORDER(v int64) int64 {
	OrderData__clinit()
	OrderData__sv_ORDER = v
	return v
	return 0
}
var OrderData__sv_ID int64 = 0
func OrderData__sget_ID() int64 {
	OrderData__clinit()
	return OrderData__sv_ID
	return 0
}
func OrderData__sset_ID(v int64) int64 {
	OrderData__clinit()
	OrderData__sv_ID = v
	return v
	return 0
}
var OrderData__sv_CUSTOMERCOMMENT int64 = 0
func OrderData__sget_CUSTOMERCOMMENT() int64 {
	OrderData__clinit()
	return OrderData__sv_CUSTOMERCOMMENT
	return 0
}
func OrderData__sset_CUSTOMERCOMMENT(v int64) int64 {
	OrderData__clinit()
	OrderData__sv_CUSTOMERCOMMENT = v
	return v
	return 0
}
var OrderData__sv_CUSTOMERCANCELCOMMENT int64 = 0
func OrderData__sget_CUSTOMERCANCELCOMMENT() int64 {
	OrderData__clinit()
	return OrderData__sv_CUSTOMERCANCELCOMMENT
	return 0
}
func OrderData__sset_CUSTOMERCANCELCOMMENT(v int64) int64 {
	OrderData__clinit()
	OrderData__sv_CUSTOMERCANCELCOMMENT = v
	return v
	return 0
}
var OrderData__sv_STORECOMMENT int64 = 0
func OrderData__sget_STORECOMMENT() int64 {
	OrderData__clinit()
	return OrderData__sv_STORECOMMENT
	return 0
}
func OrderData__sset_STORECOMMENT(v int64) int64 {
	OrderData__clinit()
	OrderData__sv_STORECOMMENT = v
	return v
	return 0
}
var OrderData__sv_STORECANCELCOMMENT int64 = 0
func OrderData__sget_STORECANCELCOMMENT() int64 {
	OrderData__clinit()
	return OrderData__sv_STORECANCELCOMMENT
	return 0
}
func OrderData__sset_STORECANCELCOMMENT(v int64) int64 {
	OrderData__clinit()
	OrderData__sv_STORECANCELCOMMENT = v
	return v
	return 0
}
func OrderData__clinit() int64 {
	if (OrderData__sinit != 0) {
		return 0
	}
	OrderData__sinit = 1
	Object__clinit()
	OrderData__sv_ORDERS = jr_literal(&jls_ac9b1df32f74, "ORDERS")
	OrderData__sv_ORDER = jr_literal(&jls_4f70c6b4d4d2, "ORDER")
	OrderData__sv_ID = jr_literal(&jls_15bb60c222eb, "ORDER_ID")
	OrderData__sv_CUSTOMERCOMMENT = jr_literal(&jls_459782e952f8, "ORDER_CUSTOMER_COMMENT")
	OrderData__sv_CUSTOMERCANCELCOMMENT = jr_literal(&jls_c714b4d69357, "ORDER_CUSTOMER_CANCEL_COMMENT")
	OrderData__sv_STORECOMMENT = jr_literal(&jls_cdfbaa2a5940, "ORDER_STORE_COMMENT")
	OrderData__sv_STORECANCELCOMMENT = jr_literal(&jls_e061f0a8c84d, "ORDER_STORE_CANCEL_COMMENT")
	return 0
	return 0
}
func OrderData__initFields(this int64) int64 {
	return 0
	return 0
}
func OrderData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return OrderData__initFields(this)
	return 0
}
func OrderData__new_0() int64 {
	OrderData__clinit()
	var this int64 = jnew(jcid_OrderData, jsize_OrderData)
	_ = this
	OrderData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_ac9b1df32f74 int64 = 0
var jls_4f70c6b4d4d2 int64 = 0
var jls_15bb60c222eb int64 = 0
var jls_459782e952f8 int64 = 0
var jls_c714b4d69357 int64 = 0
var jls_cdfbaa2a5940 int64 = 0
var jls_e061f0a8c84d int64 = 0

