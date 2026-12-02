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
// jpackage org.allbinary.business.user.commerce.inventory.basket
// jclass BasketData extends Object
var BasketData__sinit int64 = 0
var BasketData__sv_BASKET int64 = 0
func BasketData__sget_BASKET() int64 {
	BasketData__clinit()
	return BasketData__sv_BASKET
	return 0
}
func BasketData__sset_BASKET(v int64) int64 {
	BasketData__clinit()
	BasketData__sv_BASKET = v
	return v
	return 0
}
var BasketData__sv_NAME int64 = 0
func BasketData__sget_NAME() int64 {
	BasketData__clinit()
	return BasketData__sv_NAME
	return 0
}
func BasketData__sset_NAME(v int64) int64 {
	BasketData__clinit()
	BasketData__sv_NAME = v
	return v
	return 0
}
var BasketData__sv_BASKETREVIEW int64 = 0
func BasketData__sget_BASKETREVIEW() int64 {
	BasketData__clinit()
	return BasketData__sv_BASKETREVIEW
	return 0
}
func BasketData__sset_BASKETREVIEW(v int64) int64 {
	BasketData__clinit()
	BasketData__sv_BASKETREVIEW = v
	return v
	return 0
}
var BasketData__sv_TOTALWEIGHT int64 = 0
func BasketData__sget_TOTALWEIGHT() int64 {
	BasketData__clinit()
	return BasketData__sv_TOTALWEIGHT
	return 0
}
func BasketData__sset_TOTALWEIGHT(v int64) int64 {
	BasketData__clinit()
	BasketData__sv_TOTALWEIGHT = v
	return v
	return 0
}
var BasketData__sv_ITEMTOTAL int64 = 0
func BasketData__sget_ITEMTOTAL() int64 {
	BasketData__clinit()
	return BasketData__sv_ITEMTOTAL
	return 0
}
func BasketData__sset_ITEMTOTAL(v int64) int64 {
	BasketData__clinit()
	BasketData__sv_ITEMTOTAL = v
	return v
	return 0
}
var BasketData__sv_ITEMTOTALINBASKET int64 = 0
func BasketData__sget_ITEMTOTALINBASKET() int64 {
	BasketData__clinit()
	return BasketData__sv_ITEMTOTALINBASKET
	return 0
}
func BasketData__sset_ITEMTOTALINBASKET(v int64) int64 {
	BasketData__clinit()
	BasketData__sv_ITEMTOTALINBASKET = v
	return v
	return 0
}
var BasketData__sv_SUBTOTAL int64 = 0
func BasketData__sget_SUBTOTAL() int64 {
	BasketData__clinit()
	return BasketData__sv_SUBTOTAL
	return 0
}
func BasketData__sset_SUBTOTAL(v int64) int64 {
	BasketData__clinit()
	BasketData__sv_SUBTOTAL = v
	return v
	return 0
}
var BasketData__sv_ISEMPTY int64 = 0
func BasketData__sget_ISEMPTY() int64 {
	BasketData__clinit()
	return BasketData__sv_ISEMPTY
	return 0
}
func BasketData__sset_ISEMPTY(v int64) int64 {
	BasketData__clinit()
	BasketData__sv_ISEMPTY = v
	return v
	return 0
}
var BasketData__sv_INSERT int64 = 0
func BasketData__sget_INSERT() int64 {
	BasketData__clinit()
	return BasketData__sv_INSERT
	return 0
}
func BasketData__sset_INSERT(v int64) int64 {
	BasketData__clinit()
	BasketData__sv_INSERT = v
	return v
	return 0
}
var BasketData__sv_DELETE int64 = 0
func BasketData__sget_DELETE() int64 {
	BasketData__clinit()
	return BasketData__sv_DELETE
	return 0
}
func BasketData__sset_DELETE(v int64) int64 {
	BasketData__clinit()
	BasketData__sv_DELETE = v
	return v
	return 0
}
var BasketData__sv_ADJUST int64 = 0
func BasketData__sget_ADJUST() int64 {
	BasketData__clinit()
	return BasketData__sv_ADJUST
	return 0
}
func BasketData__sset_ADJUST(v int64) int64 {
	BasketData__clinit()
	BasketData__sv_ADJUST = v
	return v
	return 0
}
func BasketData__clinit() int64 {
	if (BasketData__sinit != 0) {
		return 0
	}
	BasketData__sinit = 1
	Object__clinit()
	BasketData__sv_BASKET = jr_literal(&jls_dc1adf0c200a, "BASKET")
	BasketData__sv_NAME = jr_literal(&jls_4c16e96bcf92, "NAME")
	BasketData__sv_BASKETREVIEW = jr_literal(&jls_ff095d37e419, "BASKET_REVIEW")
	BasketData__sv_TOTALWEIGHT = jr_literal(&jls_aa263741f2b3, "BASKET_TOTALWEIGTH")
	BasketData__sv_ITEMTOTAL = jr_literal(&jls_babd4e34c74d, "BASKET_ITEMTOTAL")
	BasketData__sv_ITEMTOTALINBASKET = jr_literal(&jls_833b29c36026, "BASKET_ITEMTOTALINBASKET")
	BasketData__sv_SUBTOTAL = jr_literal(&jls_b6a433b855a3, "BASKET_SUBTOTAL")
	BasketData__sv_ISEMPTY = jr_literal(&jls_304a0608a750, "BASKET_ISEMPTY")
	BasketData__sv_INSERT = jr_literal(&jls_1e748139e459, "BASKET_INSERT")
	BasketData__sv_DELETE = jr_literal(&jls_68dc203d18b7, "BASKET_DELETE")
	BasketData__sv_ADJUST = jr_literal(&jls_7ac84d624f5f, "BASKET_ADJUST")
	return 0
	return 0
}
func BasketData__initFields(this int64) int64 {
	return 0
	return 0
}
func BasketData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasketData__initFields(this)
	return 0
	return 0
}
func BasketData__new_0() int64 {
	BasketData__clinit()
	var this int64 = jnew(jcid_BasketData, jsize_BasketData)
	_ = this
	BasketData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_dc1adf0c200a int64 = 0
var jls_4c16e96bcf92 int64 = 0
var jls_ff095d37e419 int64 = 0
var jls_aa263741f2b3 int64 = 0
var jls_babd4e34c74d int64 = 0
var jls_833b29c36026 int64 = 0
var jls_b6a433b855a3 int64 = 0
var jls_304a0608a750 int64 = 0
var jls_1e748139e459 int64 = 0
var jls_68dc203d18b7 int64 = 0
var jls_7ac84d624f5f int64 = 0

