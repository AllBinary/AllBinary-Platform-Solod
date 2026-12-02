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
// jpackage org.allbinary.business.category.properties
// jclass CategoryPropertiesView extends Object implements DomNodeInterface
// jfield CategoryPropertiesView categoryPropertiesInterface
var CategoryPropertiesView__sinit int64 = 0
func CategoryPropertiesView__clinit() int64 {
	if (CategoryPropertiesView__sinit != 0) {
		return 0
	}
	CategoryPropertiesView__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func CategoryPropertiesView__initFields(this int64) int64 {
	return 0
	return 0
}
func CategoryPropertiesView__init_1(this int64, p_categoryPropertiesInterface int64) int64 {
	var l_categoryPropertiesInterface int64 = p_categoryPropertiesInterface
	_ = l_categoryPropertiesInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CategoryPropertiesView__initFields(this)
	CategoryPropertiesView__uset_categoryPropertiesInterface(this, l_categoryPropertiesInterface)
	return 0
	return 0
}
func CategoryPropertiesView__new_1(p_categoryPropertiesInterface int64) int64 {
	CategoryPropertiesView__clinit()
	var this int64 = jnew(jcid_CategoryPropertiesView, jsize_CategoryPropertiesView)
	_ = this
	CategoryPropertiesView__init_1(this, p_categoryPropertiesInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CategoryPropertiesView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_categoryNode int64 = jm_createElement_1__hS(l_document, jgetf_NAME(CategoryData__s_getInstance_0()))
	_ = l_categoryNode
	if (jexc != 0) {
		return 0
	}
	var l_newCategoryNode int64 = l_categoryNode
	_ = l_newCategoryNode
	jm_setAttribute_2__hSS(l_newCategoryNode, jgetf_LABEL(CategoryData__s_getInstance_0()), jm_getValue_0(CategoryPropertiesView__uget_categoryPropertiesInterface(this)))
	if (jexc != 0) {
		return 0
	}
	return l_categoryNode
	return 0
	return 0
}

