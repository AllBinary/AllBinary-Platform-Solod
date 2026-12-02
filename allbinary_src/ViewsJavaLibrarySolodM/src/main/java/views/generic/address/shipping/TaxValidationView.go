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
// jpackage views.generic.address.shipping
// jclass TaxValidationView extends ShippingAddressView implements ValidationComponentInterface
var TaxValidationView__sinit int64 = 0
func TaxValidationView__clinit() int64 {
	if (TaxValidationView__sinit != 0) {
		return 0
	}
	TaxValidationView__sinit = 1
	ShippingAddressView__clinit()
	return 0
	return 0
}
func TaxValidationView__initFields(this int64) int64 {
	return 0
	return 0
}
func TaxValidationView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	ShippingAddressView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	TaxValidationView__initFields(this)
	return 0
	return 0
}
func TaxValidationView__new_1(p_transformInfoInterface int64) int64 {
	TaxValidationView__clinit()
	var this int64 = jnew(jcid_TaxValidationView, jsize_TaxValidationView)
	_ = this
	TaxValidationView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TaxValidationView__m_isValid_0(this int64) int64 {
	var l_billingAddressesEntity int64 = ShippingAddressesEntity__new_1(jm_getUserName_0(jm_getWeblisketSession_0(this)))
	_ = l_billingAddressesEntity
	if (jexc != 0) {
		return 0
	}
	var l_streetAddressList int64 = jm_get_0(l_billingAddressesEntity)
	_ = l_streetAddressList
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_streetAddressList == 0))) {
		return 0
	}
	var l_size int64 = jm_size_0(l_streetAddressList)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N72579 bool = true
		_ = jfirst_N72579
		for {
			if (!jfirst_N72579) {
				l_index = ji((l_index + 1))
			}
			jfirst_N72579 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_aStreetAddress int64 = jm_get_1__hI(l_streetAddressList, l_index)
			_ = l_aStreetAddress
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_compareTo_1__hS(jm_getName_0(l_aStreetAddress), ShippingAddressData__sget_TAX()) == 0))) {
				TaxValidationView__uset_streetAddress(this, l_aStreetAddress)
				return 1
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
func TaxValidationView__m_validationInfo_0(this int64) int64 {
	return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
	return 0
	return 0
}
func TaxValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func TaxValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func TaxValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return ShippingAddressView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}

