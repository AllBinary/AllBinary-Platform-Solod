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
// jpackage org.allbinary.business.advertisement.area
// jclass AdvertisementAreaConstraints extends Object implements AdvertisementAreaConstraintsInterface
// jfield AdvertisementAreaConstraints displayInBrowserContraintsInterface twoDimensionConstraintsInterface
var AdvertisementAreaConstraints__sinit int64 = 0
func AdvertisementAreaConstraints__clinit() int64 {
	if (AdvertisementAreaConstraints__sinit != 0) {
		return 0
	}
	AdvertisementAreaConstraints__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func AdvertisementAreaConstraints__initFields(this int64) int64 {
	return 0
	return 0
}
func AdvertisementAreaConstraints__init_1(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AdvertisementAreaConstraints__initFields(this)
	var l_node int64 = DomSearchHelper__s_getNode_2__hSU(jgetf_NAME(AdvertisementAreaData__s_getInstance_0()), jm_getChildNodes_0(l_document))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	AdvertisementAreaConstraints__uset_displayInBrowserContraintsInterface(this, DisplayInBrowserContraints__new_1(l_node))
	if (jexc != 0) {
		return 0
	}
	AdvertisementAreaConstraints__uset_twoDimensionConstraintsInterface(this, TwoDimensionalConstraint__new_1(l_node))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AdvertisementAreaConstraints__new_1(p_document int64) int64 {
	AdvertisementAreaConstraints__clinit()
	var this int64 = jnew(jcid_AdvertisementAreaConstraints, jsize_AdvertisementAreaConstraints)
	_ = this
	AdvertisementAreaConstraints__init_1(this, p_document)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AdvertisementAreaConstraints__m_setDisplayInBrowserContraints_1__pO(this int64, p_displayInBrowserContraintsInterface int64) int64 {
	var l_displayInBrowserContraintsInterface int64 = p_displayInBrowserContraintsInterface
	_ = l_displayInBrowserContraintsInterface
	AdvertisementAreaConstraints__uset_displayInBrowserContraintsInterface(this, l_displayInBrowserContraintsInterface)
	return 0
	return 0
}
func AdvertisementAreaConstraints__m_getTwoDimensionContraints_1__pO(this int64, p_twoDimensionConstraintsInterface int64) int64 {
	var l_twoDimensionConstraintsInterface int64 = p_twoDimensionConstraintsInterface
	_ = l_twoDimensionConstraintsInterface
	AdvertisementAreaConstraints__uset_twoDimensionConstraintsInterface(this, l_twoDimensionConstraintsInterface)
	return 0
	return 0
}
func AdvertisementAreaConstraints__m_getDisplayInBrowserContraints_0(this int64) int64 {
	return AdvertisementAreaConstraints__uget_displayInBrowserContraintsInterface(this)
	return 0
	return 0
}
func AdvertisementAreaConstraints__m_getTwoDimensionContraints_0(this int64) int64 {
	return AdvertisementAreaConstraints__uget_twoDimensionConstraintsInterface(this)
	return 0
	return 0
}

