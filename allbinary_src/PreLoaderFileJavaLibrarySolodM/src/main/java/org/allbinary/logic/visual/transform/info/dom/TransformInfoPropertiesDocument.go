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
// jpackage org.allbinary.logic.visual.transform.info.dom
// jclass TransformInfoPropertiesDocument extends Object
// jfield TransformInfoPropertiesDocument logUtil document
var TransformInfoPropertiesDocument__sinit int64 = 0
func TransformInfoPropertiesDocument__clinit() int64 {
	if (TransformInfoPropertiesDocument__sinit != 0) {
		return 0
	}
	TransformInfoPropertiesDocument__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func TransformInfoPropertiesDocument__initFields(this int64) int64 {
	TransformInfoPropertiesDocument__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoPropertiesDocument__init_1(this int64, p_filePath int64) int64 {
	var l_filePath int64 = p_filePath
	_ = l_filePath
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfoPropertiesDocument__initFields(this)
	var l_xmlFile int64 = AbFile__s_createAbFile_1__hS(l_filePath)
	_ = l_xmlFile
	if (jexc != 0) {
		return 0
	}
	TransformInfoPropertiesDocument__uset_document(this, DomDocumentFileHelper__s_createDocument_1__hO(l_xmlFile))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfoPropertiesDocument__new_1(p_filePath int64) int64 {
	TransformInfoPropertiesDocument__clinit()
	var this int64 = jnew(jcid_TransformInfoPropertiesDocument, jsize_TransformInfoPropertiesDocument)
	_ = this
	TransformInfoPropertiesDocument__init_1(this, p_filePath)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfoPropertiesDocument__m_toTransformInfoPropertiesHashMap_0(this int64) int64 {
	for {
		var l_transformInfoPropertiesHashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_transformInfoPropertiesHashMap
		if (jexc != 0) {
			break
		}
		var l_transformInfosNode int64 = jm_item_1__hI(jm_getElementsByTagName_1__hS(TransformInfoPropertiesDocument__uget_document(this), jgetf_NAME(TransformInfosData__s_getInstance_0())), 0)
		_ = l_transformInfosNode
		if (jexc != 0) {
			break
		}
		var l_transformInfosChildNodeList int64 = jm_getChildNodes_0(l_transformInfosNode)
		_ = l_transformInfosChildNodeList
		if (jexc != 0) {
			break
		}
		var l_transformInfoNodeVector int64 = DomSearchHelper__s_getAllNodes_2__hSO(jgetf_NAME(TransformInfoData__s_getInstance_0()), l_transformInfosChildNodeList)
		_ = l_transformInfoNodeVector
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformInfoPropertiesDocument__uget_logUtil(this), jr_concat(jr_literal(&jls_db77f37fce1b, "Size: "), jr_strOfLong(jm_size_0(l_transformInfoNodeVector))), this, jr_literal(&jls_8ffaf304dc70, "toTransformInfoPropertiesHashMap()"))
			if (jexc != 0) {
				break
			}
		}
		var l_size int64 = jm_size_0(l_transformInfoNodeVector)
		_ = l_size
		if (jexc != 0) {
			break
		}
		var l_node int64 = 0
		_ = l_node
		var l_transformInfoProperties int64 = 0
		_ = l_transformInfoProperties
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N71845 bool = true
			_ = jfirst_N71845
			for {
				if (!jfirst_N71845) {
					l_index = ji((l_index + 1))
				}
				jfirst_N71845 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				l_node = jm_get_1__hI(l_transformInfoNodeVector, l_index)
				if (jexc != 0) {
					break
				}
				l_transformInfoProperties = jm_getInstance_1__hO(TransformInfoPropertiesFactory__s_getInstance_0(), l_node)
				if (jexc != 0) {
					break
				}
				jm_put_2__hSO(l_transformInfoPropertiesHashMap, jm_getName_0(l_transformInfoProperties), l_transformInfoProperties)
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		return l_transformInfoPropertiesHashMap
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_commonStrings int64 = CommonStrings__s_getInstance_0()
			_ = l_commonStrings
			if (jexc != 0) {
				return 0
			}
			jm_put_4__hSOSU(TransformInfoPropertiesDocument__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_8ffaf304dc70, "toTransformInfoPropertiesHashMap()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_db77f37fce1b int64 = 0
var jls_8ffaf304dc70 int64 = 0

