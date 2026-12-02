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
// jclass ValidationView extends ShippingAddressesView implements ValidationComponentInterface
var ValidationView__sinit int64 = 0
func ValidationView__clinit() int64 {
	if (ValidationView__sinit != 0) {
		return 0
	}
	ValidationView__sinit = 1
	ShippingAddressesView__clinit()
	return 0
	return 0
}
func ValidationView__initFields(this int64) int64 {
	return 0
	return 0
}
func ValidationView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	ShippingAddressesView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	ValidationView__initFields(this)
	return 0
	return 0
}
func ValidationView__new_1(p_transformInfoInterface int64) int64 {
	ValidationView__clinit()
	var this int64 = jnew(jcid_ValidationView, jsize_ValidationView)
	_ = this
	ValidationView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ValidationView__m_isValid_0(this int64) int64 {
	var l_billingAddressesEntity int64 = ShippingAddressesEntity__new_1(jm_getUserName_0(jm_getWeblisketSession_0(this)))
	_ = l_billingAddressesEntity
	if (jexc != 0) {
		return 0
	}
	ValidationView__uset_streetAddressList(this, jm_get_0(l_billingAddressesEntity))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((ValidationView__uget_streetAddressList(this) == 0))) {
		return 0
	}
	var l_size int64 = jm_size_0(ValidationView__uget_streetAddressList(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N72273 bool = true
		_ = jfirst_N72273
		for {
			if (!jfirst_N72273) {
				l_index = ji((l_index + 1))
			}
			jfirst_N72273 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_streetAddress int64 = jm_get_1__hI(ValidationView__uget_streetAddressList(this), l_index)
			_ = l_streetAddress
			if (jexc != 0) {
				break
			}
			if jt(jb((jm_isValid_0(l_streetAddress) == 0))) {
				jm_remove_1__hO(ValidationView__uget_streetAddressList(this), l_streetAddress)
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_size_0(ValidationView__uget_streetAddressList(this)) < 1))) {
		return 0
	}
	return 1
	return 0
	return 0
}
func ValidationView__m_validationInfo_0(this int64) int64 {
	return jr_literal(&jls_01fd61b2cdbc, "No Shipping Addresses to display.<br />")
	return 0
	return 0
}
func ValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func ValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func ValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return ShippingAddressesView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_01fd61b2cdbc int64 = 0

