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
// jclass NewValidationView extends ShippingAddressView implements ValidationComponentInterface
var NewValidationView__sinit int64 = 0
func NewValidationView__clinit() int64 {
	if (NewValidationView__sinit != 0) {
		return 0
	}
	NewValidationView__sinit = 1
	ShippingAddressView__clinit()
	return 0
	return 0
}
func NewValidationView__initFields(this int64) int64 {
	return 0
	return 0
}
func NewValidationView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	ShippingAddressView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	NewValidationView__initFields(this)
	return 0
	return 0
}
func NewValidationView__new_1(p_transformInfoInterface int64) int64 {
	NewValidationView__clinit()
	var this int64 = jnew(jcid_NewValidationView, jsize_NewValidationView)
	_ = this
	NewValidationView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func NewValidationView__m_isValid_0(this int64) int64 {
	NewValidationView__uset_streetAddress(this, StreetAddress__new_0())
	if (jexc != 0) {
		return 0
	}
	return 1
	return 0
	return 0
}
func NewValidationView__m_validationInfo_0(this int64) int64 {
	return jr_literal(&jls_763f9dc7c08d, "Please contact the administrator.")
	return 0
	return 0
}
func NewValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func NewValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func NewValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return ShippingAddressView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_763f9dc7c08d int64 = 0

