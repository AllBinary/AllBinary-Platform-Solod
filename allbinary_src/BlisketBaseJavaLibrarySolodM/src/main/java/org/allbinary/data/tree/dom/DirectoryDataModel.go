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
// jpackage org.allbinary.data.tree.dom
// jclass DirectoryDataModel extends Object implements DomNodeInterface TransformInterface
// jfield DirectoryDataModel fileBasicArrayList transformDocumentInterface NO_TYPE
var DirectoryDataModel__sinit int64 = 0
func DirectoryDataModel__clinit() int64 {
	if (DirectoryDataModel__sinit != 0) {
		return 0
	}
	DirectoryDataModel__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func DirectoryDataModel__initFields(this int64) int64 {
	DirectoryDataModel__uset_NO_TYPE(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DirectoryDataModel__init_1(this int64, p_file int64) int64 {
	var l_file int64 = p_file
	_ = l_file
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	DirectoryDataModel__initFields(this)
	DirectoryDataModel__uset_fileBasicArrayList(this, jm_search_1__hO(Directory__s_getInstance_0(), l_file))
	if (jexc != 0) {
		return 0
	}
	DirectoryDataModel__uset_transformDocumentInterface(this, TransformDocumentFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DirectoryDataModel__new_1(p_file int64) int64 {
	DirectoryDataModel__clinit()
	var this int64 = jnew(jcid_DirectoryDataModel, jsize_DirectoryDataModel)
	_ = this
	DirectoryDataModel__init_1(this, p_file)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DirectoryDataModel__m_getTypeId_0(this int64) int64 {
	return DirectoryDataModel__uget_NO_TYPE(this)
	return 0
	return 0
}
func DirectoryDataModel__m_getTransformInfoInterface_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func DirectoryDataModel__m_setTransformDocumentInterface_1__pO(this int64, p_transformDocumentInterface int64) int64 {
	var l_transformDocumentInterface int64 = p_transformDocumentInterface
	_ = l_transformDocumentInterface
	DirectoryDataModel__uset_transformDocumentInterface(this, l_transformDocumentInterface)
	return 0
	return 0
}
func DirectoryDataModel__m_getTransformDocumentInterface_0(this int64) int64 {
	return DirectoryDataModel__uget_transformDocumentInterface(this)
	return 0
	return 0
}
func DirectoryDataModel__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_dirNode int64 = jm_createElement_1__hS(l_document, jr_literal(&jls_da36bd29ea9b, "dir"))
	_ = l_dirNode
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(DirectoryDataModel__uget_fileBasicArrayList(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	var l_nextFile int64 = 0
	_ = l_nextFile
	var l_fileNode int64 = 0
	_ = l_fileNode
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69687 bool = true
		_ = jfirst_N69687
		for {
			if (!jfirst_N69687) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69687 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			l_nextFile = jm_get_1__hI(DirectoryDataModel__uget_fileBasicArrayList(this), l_index)
			if (jexc != 0) {
				break
			}
			l_fileNode = jm_toXmlNode_1__hO(FileDomDataModel__new_1(l_nextFile), l_document)
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hO(l_dirNode, l_fileNode)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_dirNode
	return 0
	return 0
}
func DirectoryDataModel__m_toXmlDoc_0(this int64) int64 {
	return jm_getDoc_0(jm_getTransformDocumentInterface_0(this))
	return 0
	return 0
}
func DirectoryDataModel__m_view_0(this int64) int64 {
	var l_node int64 = jm_toXmlNode_1__hU(this, jm_getDoc_0(jm_getTransformDocumentInterface_0(this)))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hO(jm_getBaseNode_0(jm_getTransformDocumentInterface_0(this)), l_node)
	if (jexc != 0) {
		return 0
	}
	return XmlDocumentHelper__s_toString_1__hU(jm_getDoc_0(jm_getTransformDocumentInterface_0(this)))
	return 0
	return 0
}
var jls_da36bd29ea9b int64 = 0

