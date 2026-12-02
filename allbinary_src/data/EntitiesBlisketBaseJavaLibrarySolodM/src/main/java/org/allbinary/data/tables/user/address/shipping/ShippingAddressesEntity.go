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
// jpackage org.allbinary.data.tables.user.address.shipping
// jclass ShippingAddressesEntity extends StreetAddressesEntity
// jfield ShippingAddressesEntity TABLENAME
var ShippingAddressesEntity__sinit int64 = 0
func ShippingAddressesEntity__clinit() int64 {
	if (ShippingAddressesEntity__sinit != 0) {
		return 0
	}
	ShippingAddressesEntity__sinit = 1
	StreetAddressesEntity__clinit()
	return 0
	return 0
}
func ShippingAddressesEntity__initFields(this int64) int64 {
	ShippingAddressesEntity__uset_TABLENAME(this, jr_literal(&jls_1d4d14d0ab26, "shipping"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ShippingAddressesEntity__init_1(this int64, p_userName int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	StreetAddressesEntity__init_1(this, l_userName)
	if (jexc != 0) {
		return 0
	}
	ShippingAddressesEntity__initFields(this)
	ShippingAddressesEntity__u_setTableName_1__hS(this, ShippingAddressesEntity__uget_TABLENAME(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ShippingAddressesEntity__new_1(p_userName int64) int64 {
	ShippingAddressesEntity__clinit()
	var this int64 = jnew(jcid_ShippingAddressesEntity, jsize_ShippingAddressesEntity)
	_ = this
	ShippingAddressesEntity__init_1(this, p_userName)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_1d4d14d0ab26 int64 = 0

