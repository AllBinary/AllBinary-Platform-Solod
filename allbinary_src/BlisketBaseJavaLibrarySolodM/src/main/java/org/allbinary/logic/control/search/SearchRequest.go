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
// jpackage org.allbinary.logic.control.search
// jclass SearchRequest extends AbContext
// jfield SearchRequest xslFile pageName contentType searchParams storeFront
var SearchRequest__sinit int64 = 0
func SearchRequest__clinit() int64 {
	if (SearchRequest__sinit != 0) {
		return 0
	}
	SearchRequest__sinit = 1
	AbContext__clinit()
	return 0
	return 0
}
func SearchRequest__initFields(this int64) int64 {
	return 0
	return 0
}
func SearchRequest__init_6(this int64, p_storeFront int64, p_searchParams int64, p_xslFile int64, p_contentType int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	var l_storeFront int64 = p_storeFront
	_ = l_storeFront
	var l_searchParams int64 = p_searchParams
	_ = l_searchParams
	var l_xslFile int64 = p_xslFile
	_ = l_xslFile
	var l_contentType int64 = p_contentType
	_ = l_contentType
	var l_propertiesHashMap int64 = p_propertiesHashMap
	_ = l_propertiesHashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	AbContext__init_2(this, l_propertiesHashMap, l_pageContext)
	if (jexc != 0) {
		return 0
	}
	SearchRequest__initFields(this)
	SearchRequest__uset_storeFront(this, l_storeFront)
	SearchRequest__uset_searchParams(this, l_searchParams)
	SearchRequest__uset_xslFile(this, l_xslFile)
	SearchRequest__uset_pageName(this, SearchRequest__uget_pageName(this))
	SearchRequest__uset_contentType(this, l_contentType)
	return 0
	return 0
}
func SearchRequest__new_6(p_storeFront int64, p_searchParams int64, p_xslFile int64, p_contentType int64, p_propertiesHashMap int64, p_pageContext int64) int64 {
	SearchRequest__clinit()
	var this int64 = jnew(jcid_SearchRequest, jsize_SearchRequest)
	_ = this
	SearchRequest__init_6(this, p_storeFront, p_searchParams, p_xslFile, p_contentType, p_propertiesHashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func SearchRequest__m_setStoreFront_1__pO(this int64, p_storeFront int64) int64 {
	var l_storeFront int64 = p_storeFront
	_ = l_storeFront
	SearchRequest__uset_storeFront(this, l_storeFront)
	return 0
	return 0
}
func SearchRequest__m_setParams_1__pO(this int64, p_searchParams int64) int64 {
	var l_searchParams int64 = p_searchParams
	_ = l_searchParams
	SearchRequest__uset_searchParams(this, l_searchParams)
	return 0
	return 0
}
func SearchRequest__m_setXslFile_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	SearchRequest__uset_xslFile(this, l_value)
	return 0
	return 0
}
func SearchRequest__m_setFileBaseName_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	SearchRequest__uset_pageName(this, l_value)
	return 0
	return 0
}
func SearchRequest__m_setContentType_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	SearchRequest__uset_contentType(this, l_value)
	return 0
	return 0
}
func SearchRequest__m_getStoreFront_0(this int64) int64 {
	return SearchRequest__uget_storeFront(this)
	return 0
	return 0
}
func SearchRequest__m_getParams_0(this int64) int64 {
	return SearchRequest__uget_searchParams(this)
	return 0
	return 0
}
func SearchRequest__m_getXslFile_0(this int64) int64 {
	return SearchRequest__uget_xslFile(this)
	return 0
	return 0
}
func SearchRequest__m_getFileBaseName_0(this int64) int64 {
	return SearchRequest__uget_pageName(this)
	return 0
	return 0
}
func SearchRequest__m_getContentType_0(this int64) int64 {
	return SearchRequest__uget_contentType(this)
	return 0
	return 0
}
func SearchRequest__m_getFileBaseNameNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return ModDomHelper__s_createNameValueNodes_3__hOSO(l_document, SearchData__sget_FILENAME(), jm_getFileBaseName_0(this))
	return 0
	return 0
}

