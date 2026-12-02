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
// jpackage org.allbinary.business.category.properties.root
// jclass RootCategoryPropertiesAbstract extends Object implements RootCategoryPropertiesInterface
// jfield RootCategoryPropertiesAbstract category fileName
var RootCategoryPropertiesAbstract__sinit int64 = 0
func RootCategoryPropertiesAbstract__clinit() int64 {
	if (RootCategoryPropertiesAbstract__sinit != 0) {
		return 0
	}
	RootCategoryPropertiesAbstract__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func RootCategoryPropertiesAbstract__initFields(this int64) int64 {
	RootCategoryPropertiesAbstract__uset_category(this, jgetf_ROOTCATEGORY(CategoryData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	RootCategoryPropertiesAbstract__uset_fileName(this, jr_concat(jr_concat(RootCategoryPropertiesAbstract__uget_category(this), jgetf_EXTENSION_SEP(AbPathData__s_getInstance_0())), jgetf_UNCRYPTED_EXTENSION(CategoryData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RootCategoryPropertiesAbstract__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	RootCategoryPropertiesAbstract__initFields(this)
	return 0
	return 0
}
func RootCategoryPropertiesAbstract__new_0() int64 {
	RootCategoryPropertiesAbstract__clinit()
	var this int64 = jnew(jcid_RootCategoryPropertiesAbstract, jsize_RootCategoryPropertiesAbstract)
	_ = this
	RootCategoryPropertiesAbstract__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func RootCategoryPropertiesAbstract__m_getKey_0(this int64) int64 {
	return jm_getValue_0(this)
	return 0
	return 0
}
func RootCategoryPropertiesAbstract__m_getValue_0(this int64) int64 {
	return RootCategoryPropertiesAbstract__uget_category(this)
	return 0
	return 0
}
func RootCategoryPropertiesAbstract__m_setValue_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	jthrow(Exception__new_1(jr_literal(&jls_a78be67834a4, "No Value Allowed")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RootCategoryPropertiesAbstract__m_setRootFilePath_1__pO(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	jthrow(RuntimeException__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RootCategoryPropertiesAbstract__m_setRootFilePath_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	jthrow(Exception__new_1(jr_literal(&jls_a78be67834a4, "No Value Allowed")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RootCategoryPropertiesAbstract__m_getRootFilePath_0(this int64) int64 {
	jthrow(Exception__new_1(jr_literal(&jls_a78be67834a4, "No Value Allowed")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RootCategoryPropertiesAbstract__m_isRealRoot_0(this int64) int64 {
	jthrow(Exception__new_1(jr_literal(&jls_1956a1f0d0d0, "No A Real Root")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RootCategoryPropertiesAbstract__m_isRoot_0(this int64) int64 {
	jthrow(Exception__new_1(jr_literal(&jls_b71c7408f70c, "Root but not implemented")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RootCategoryPropertiesAbstract__m_getWebAppPath_1__pO(this int64, p_categoryHierarchyInterface int64) int64 {
	var l_categoryHierarchyInterface int64 = p_categoryHierarchyInterface
	_ = l_categoryHierarchyInterface
	jthrow(Exception__new_1(jr_literal(&jls_efc2ef9383bf, "Not Root")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func RootCategoryPropertiesAbstract__m_getPath_1__pO(this int64, p_categoryHierarchyInterface int64) int64 {
	var l_categoryHierarchyInterface int64 = p_categoryHierarchyInterface
	_ = l_categoryHierarchyInterface
	return AbPath__s_createAbPath_0()
	return 0
	return 0
}
func RootCategoryPropertiesAbstract__m_getFileName_0(this int64) int64 {
	return RootCategoryPropertiesAbstract__uget_fileName(this)
	return 0
	return 0
}
func RootCategoryPropertiesAbstract__m_isValid_0(this int64) int64 {
	return 1
	return 0
	return 0
}
func RootCategoryPropertiesAbstract__m_toHashMap_0(this int64) int64 {
	var l_categoryHashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_categoryHashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_categoryHashMap, jgetf_NAME(CategoryData__s_getInstance_0()), RootCategoryPropertiesAbstract__uget_category(this))
	if (jexc != 0) {
		return 0
	}
	return l_categoryHashMap
	return 0
	return 0
}
func RootCategoryPropertiesAbstract__m_toVector_0(this int64) int64 {
	var l_categoryVector int64 = BasicArrayListD__new_0()
	_ = l_categoryVector
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_categoryVector, RootCategoryPropertiesAbstract__uget_category(this))
	if (jexc != 0) {
		return 0
	}
	return l_categoryVector
	return 0
	return 0
}
func RootCategoryPropertiesAbstract__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func RootCategoryPropertiesAbstract__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func RootCategoryPropertiesAbstract__m_validationInfo_0(this int64) int64 {
	return 0
	return 0
	return 0
}
var jls_a78be67834a4 int64 = 0
var jls_1956a1f0d0d0 int64 = 0
var jls_b71c7408f70c int64 = 0
var jls_efc2ef9383bf int64 = 0

