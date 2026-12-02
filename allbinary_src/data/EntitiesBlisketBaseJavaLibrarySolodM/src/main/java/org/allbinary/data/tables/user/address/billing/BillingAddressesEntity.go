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
// jpackage org.allbinary.data.tables.user.address.billing
// jclass BillingAddressesEntity extends StreetAddressesEntity
// jfield BillingAddressesEntity TABLENAME
var BillingAddressesEntity__sinit int64 = 0
func BillingAddressesEntity__clinit() int64 {
	if (BillingAddressesEntity__sinit != 0) {
		return 0
	}
	BillingAddressesEntity__sinit = 1
	StreetAddressesEntity__clinit()
	return 0
	return 0
}
func BillingAddressesEntity__initFields(this int64) int64 {
	BillingAddressesEntity__uset_TABLENAME(this, jr_literal(&jls_d763fb6c36c5, "billing"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BillingAddressesEntity__init_1(this int64, p_userName int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	StreetAddressesEntity__init_1(this, l_userName)
	if (jexc != 0) {
		return 0
	}
	BillingAddressesEntity__initFields(this)
	BillingAddressesEntity__u_setTableName_1__hS(this, BillingAddressesEntity__uget_TABLENAME(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BillingAddressesEntity__new_1(p_userName int64) int64 {
	BillingAddressesEntity__clinit()
	var this int64 = jnew(jcid_BillingAddressesEntity, jsize_BillingAddressesEntity)
	_ = this
	BillingAddressesEntity__init_1(this, p_userName)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_d763fb6c36c5 int64 = 0

