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
// jclass StoreThemeCategoriesView extends Object implements DomNodeInterface
// jfield StoreThemeCategoriesView categoryInterface
var StoreThemeCategoriesView__sinit int64 = 0
func StoreThemeCategoriesView__clinit() int64 {
	if (StoreThemeCategoriesView__sinit != 0) {
		return 0
	}
	StoreThemeCategoriesView__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func StoreThemeCategoriesView__initFields(this int64) int64 {
	return 0
	return 0
}
func StoreThemeCategoriesView__init_1(this int64, p_categoryInterface int64) int64 {
	var l_categoryInterface int64 = p_categoryInterface
	_ = l_categoryInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreThemeCategoriesView__initFields(this)
	StoreThemeCategoriesView__uset_categoryInterface(this, l_categoryInterface)
	return 0
	return 0
}
func StoreThemeCategoriesView__new_1(p_categoryInterface int64) int64 {
	StoreThemeCategoriesView__clinit()
	var this int64 = jnew(jcid_StoreThemeCategoriesView, jsize_StoreThemeCategoriesView)
	_ = this
	StoreThemeCategoriesView__init_1(this, p_categoryInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreThemeCategoriesView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = jm_toXmlNode_1__hO(StoreThemeCategoryView__new_1(StoreThemeCategoriesView__uget_categoryInterface(this)), l_document)
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_childArray int64 = jm_toArray_0(jm_getChildNodes_0(StoreThemeCategoriesView__uget_categoryInterface(this)))
	_ = l_childArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_childArray)
	_ = l_size
	{
		var l_i int64 = 0
		_ = l_i
		var jfirst_N68108 bool = true
		_ = jfirst_N68108
		for {
			if (!jfirst_N68108) {
				l_i = ji((l_i + 1))
			}
			jfirst_N68108 = false
			if (!jt(jb((l_i < l_size)))) {
				break
			}
			var l_childCategoryInterface int64 = jr_aget(l_childArray, l_i)
			_ = l_childCategoryInterface
			if (jexc != 0) {
				break
			}
			var l_childCategoryNode int64 = jm_toXmlNode_1__hO(StoreThemeCategoriesView__new_1(l_childCategoryInterface), l_document)
			_ = l_childCategoryNode
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hO(l_node, l_childCategoryNode)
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

