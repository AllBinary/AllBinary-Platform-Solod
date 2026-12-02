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
// jpackage org.allbinary.business.category
// jclass CategoryComponent extends CategoryView implements TransformInterface
// jfield CategoryComponent NO_TYPE
var CategoryComponent__sinit int64 = 0
func CategoryComponent__clinit() int64 {
	if (CategoryComponent__sinit != 0) {
		return 0
	}
	CategoryComponent__sinit = 1
	CategoryView__clinit()
	return 0
	return 0
}
func CategoryComponent__initFields(this int64) int64 {
	CategoryComponent__uset_NO_TYPE(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CategoryComponent__init_1(this int64, p_categoryInterface int64) int64 {
	var l_categoryInterface int64 = p_categoryInterface
	_ = l_categoryInterface
	CategoryView__init_1(this, l_categoryInterface)
	if (jexc != 0) {
		return 0
	}
	CategoryComponent__initFields(this)
	return 0
	return 0
}
func CategoryComponent__new_1(p_categoryInterface int64) int64 {
	CategoryComponent__clinit()
	var this int64 = jnew(jcid_CategoryComponent, jsize_CategoryComponent)
	_ = this
	CategoryComponent__init_1(this, p_categoryInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CategoryComponent__m_getTypeId_0(this int64) int64 {
	return CategoryComponent__uget_NO_TYPE(this)
	return 0
	return 0
}
func CategoryComponent__m_getTransformDocumentInterface_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func CategoryComponent__m_getTransformInfoInterface_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func CategoryComponent__m_setTransformDocumentInterface_1__pO(this int64, p_viewDocumentInterface int64) int64 {
	var l_viewDocumentInterface int64 = p_viewDocumentInterface
	_ = l_viewDocumentInterface
	return 0
	return 0
}
func CategoryComponent__m_toXmlDoc_0(this int64) int64 {
	var l_document int64 = DomDocumentHelper__s_create_0()
	_ = l_document
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hU(l_document, jm_toXmlNode_1__hO(CategoryView__new_1(jm_getCategoryInterface_0(this)), l_document))
	if (jexc != 0) {
		return 0
	}
	return l_document
	return 0
	return 0
}
func CategoryComponent__m_view_0(this int64) int64 {
	return 0
	return 0
	return 0
}

