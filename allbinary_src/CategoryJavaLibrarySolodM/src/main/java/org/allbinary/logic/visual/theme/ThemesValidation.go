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
// jpackage org.allbinary.logic.visual.theme
// jclass ThemesValidation extends Validation implements DomNodeInterface
// jfield ThemesValidation themeVector
var ThemesValidation__sinit int64 = 0
func ThemesValidation__clinit() int64 {
	if (ThemesValidation__sinit != 0) {
		return 0
	}
	ThemesValidation__sinit = 1
	Validation__clinit()
	return 0
	return 0
}
func ThemesValidation__initFields(this int64) int64 {
	return 0
	return 0
}
func ThemesValidation__init_0(this int64) int64 {
	Validation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ThemesValidation__initFields(this)
	ThemesValidation__uset_themeVector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ThemesValidation__new_0() int64 {
	ThemesValidation__clinit()
	var this int64 = jnew(jcid_ThemesValidation, jsize_ThemesValidation)
	_ = this
	ThemesValidation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ThemesValidation__init_1(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	Validation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ThemesValidation__initFields(this)
	return 0
	return 0
}
func ThemesValidation__new_1(p_node int64) int64 {
	ThemesValidation__clinit()
	var this int64 = jnew(jcid_ThemesValidation, jsize_ThemesValidation)
	_ = this
	ThemesValidation__init_1(this, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ThemesValidation__init_b_1(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	Validation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ThemesValidation__initFields(this)
	return 0
	return 0
}
func ThemesValidation__new_b_1(p_hashMap int64) int64 {
	ThemesValidation__clinit()
	var this int64 = jnew(jcid_ThemesValidation, jsize_ThemesValidation)
	_ = this
	ThemesValidation__init_b_1(this, p_hashMap)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ThemesValidation__m_isValid_0(this int64) int64 {
	return 1
	return 0
	return 0
}
func ThemesValidation__m_validationInfo_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func ThemesValidation__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func ThemesValidation__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func ThemesValidation__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = jm_createElement_1__hS(l_document, jgetf_NAME(ThemesData__s_getInstance_0()))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(ThemesValidation__uget_themeVector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N68921 bool = true
		_ = jfirst_N68921
		for {
			if (!jfirst_N68921) {
				l_i = ji((l_i + 1))
			}
			jfirst_N68921 = false
			if (!jt(jb((l_i < l_size)))) {
				break
			}
			var l_themeDomNodeInterface int64 = jm_get_1__hI(ThemesValidation__uget_themeVector(this), l_i)
			_ = l_themeDomNodeInterface
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(l_themeDomNodeInterface, l_document))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}

