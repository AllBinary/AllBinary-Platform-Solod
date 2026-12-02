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
// jpackage org.allbinary.business.user.commerce.money.tax.components
// jclass TaxData extends Object
var TaxData__sinit int64 = 0
var TaxData__sv_NAME int64 = 0
func TaxData__sget_NAME() int64 {
	TaxData__clinit()
	return TaxData__sv_NAME
	return 0
}
func TaxData__sset_NAME(v int64) int64 {
	TaxData__clinit()
	TaxData__sv_NAME = v
	return v
	return 0
}
var TaxData__sv_RATE int64 = 0
func TaxData__sget_RATE() int64 {
	TaxData__clinit()
	return TaxData__sv_RATE
	return 0
}
func TaxData__sset_RATE(v int64) int64 {
	TaxData__clinit()
	TaxData__sv_RATE = v
	return v
	return 0
}
func TaxData__clinit() int64 {
	if (TaxData__sinit != 0) {
		return 0
	}
	TaxData__sinit = 1
	Object__clinit()
	TaxData__sv_NAME = jr_literal(&jls_d4a3cdbad20f, "TAX_NAME")
	TaxData__sv_RATE = jr_literal(&jls_c9e873c4b00b, "TAX_RATE")
	return 0
	return 0
}
func TaxData__initFields(this int64) int64 {
	return 0
	return 0
}
func TaxData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TaxData__initFields(this)
	return 0
	return 0
}
func TaxData__new_0() int64 {
	TaxData__clinit()
	var this int64 = jnew(jcid_TaxData, jsize_TaxData)
	_ = this
	TaxData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_d4a3cdbad20f int64 = 0
var jls_c9e873c4b00b int64 = 0

