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
// jpackage org.allbinary.business.category.store.theme
// jclass StoreThemeCategoryPathView extends CategoryView implements DomNodeInterface
var StoreThemeCategoryPathView__sinit int64 = 0
func StoreThemeCategoryPathView__clinit() int64 {
	if (StoreThemeCategoryPathView__sinit != 0) {
		return 0
	}
	StoreThemeCategoryPathView__sinit = 1
	CategoryView__clinit()
	return 0
	return 0
}
func StoreThemeCategoryPathView__initFields(this int64) int64 {
	return 0
	return 0
}
func StoreThemeCategoryPathView__init_1(this int64, p_categoryInterface int64) int64 {
	var l_categoryInterface int64 = p_categoryInterface
	_ = l_categoryInterface
	CategoryView__init_1(this, l_categoryInterface)
	if (jexc != 0) {
		return 0
	}
	StoreThemeCategoryPathView__initFields(this)
	return 0
	return 0
}
func StoreThemeCategoryPathView__new_1(p_categoryInterface int64) int64 {
	StoreThemeCategoryPathView__clinit()
	var this int64 = jnew(jcid_StoreThemeCategoryPathView, jsize_StoreThemeCategoryPathView)
	_ = this
	StoreThemeCategoryPathView__init_1(this, p_categoryInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreThemeCategoryPathView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = CategoryView__m_toXmlNode_1__hO(this, l_document)
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_storeThemeCategoryInterface int64 = jm_getCategoryInterface_0(this)
	_ = l_storeThemeCategoryInterface
	if (jexc != 0) {
		return 0
	}
	var l_themeArray int64 = jm_toArray_0(jm_getThemes_0(l_storeThemeCategoryInterface))
	_ = l_themeArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_themeArray)
	_ = l_size
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N68781 bool = true
		_ = jfirst_N68781
		for {
			if (!jfirst_N68781) {
				l_i = ji((l_i + 1))
			}
			jfirst_N68781 = false
			if (!jt(jb((l_i < l_size)))) {
				break
			}
			var l_themeValidation int64 = jr_aget(l_themeArray, l_i)
			_ = l_themeValidation
			if (jexc != 0) {
				break
			}
			var l_domNodeInterface int64 = ThemePropertiesView__new_1(l_themeValidation)
			_ = l_domNodeInterface
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(l_domNodeInterface, l_document))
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

