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
// jpackage views.compound.objectConfig
// jclass CompoundContextTransformInfoObjectConfig extends GenericStoreTransformInfoObjectConfig
// jfield CompoundContextTransformInfoObjectConfig logUtil
var CompoundContextTransformInfoObjectConfig__sinit int64 = 0
func CompoundContextTransformInfoObjectConfig__clinit() int64 {
	if (CompoundContextTransformInfoObjectConfig__sinit != 0) {
		return 0
	}
	CompoundContextTransformInfoObjectConfig__sinit = 1
	GenericStoreTransformInfoObjectConfig__clinit()
	return 0
	return 0
}
func CompoundContextTransformInfoObjectConfig__initFields(this int64) int64 {
	CompoundContextTransformInfoObjectConfig__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CompoundContextTransformInfoObjectConfig__init_2(this int64, p_abeClientInformation int64, p_transformInfoInterface int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	GenericStoreTransformInfoObjectConfig__init_2(this, l_abeClientInformation, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	CompoundContextTransformInfoObjectConfig__initFields(this)
	return 0
	return 0
}
func CompoundContextTransformInfoObjectConfig__new_2(p_abeClientInformation int64, p_transformInfoInterface int64) int64 {
	CompoundContextTransformInfoObjectConfig__clinit()
	var this int64 = jnew(jcid_CompoundContextTransformInfoObjectConfig, jsize_CompoundContextTransformInfoObjectConfig)
	_ = this
	CompoundContextTransformInfoObjectConfig__init_2(this, p_abeClientInformation, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CompoundContextTransformInfoObjectConfig__init_3(this int64, p_abeClientInformation int64, p_transformInfoInterface int64, p_document int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_document int64 = p_document
	_ = l_document
	GenericStoreTransformInfoObjectConfig__init_3(this, l_abeClientInformation, l_transformInfoInterface, l_document)
	if (jexc != 0) {
		return 0
	}
	CompoundContextTransformInfoObjectConfig__initFields(this)
	jm_setDocument_1__hU(this, jm_generate_1__hU(this, jm_toXmlDoc_0(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CompoundContextTransformInfoObjectConfig__new_3(p_abeClientInformation int64, p_transformInfoInterface int64, p_document int64) int64 {
	CompoundContextTransformInfoObjectConfig__clinit()
	var this int64 = jnew(jcid_CompoundContextTransformInfoObjectConfig, jsize_CompoundContextTransformInfoObjectConfig)
	_ = this
	CompoundContextTransformInfoObjectConfig__init_3(this, p_abeClientInformation, p_transformInfoInterface, p_document)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CompoundContextTransformInfoObjectConfig__init_4(this int64, p_abeClientInformation int64, p_transformInfoInterface int64, p_name int64, p_type int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_name int64 = p_name
	_ = l_name
	var l_type int64 = p_type
	_ = l_type
	GenericStoreTransformInfoObjectConfig__init_4(this, l_abeClientInformation, l_transformInfoInterface, l_name, l_type)
	if (jexc != 0) {
		return 0
	}
	CompoundContextTransformInfoObjectConfig__initFields(this)
	jm_setDocument_1__hU(this, jm_generate_1__hU(this, jm_toXmlDoc_0(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CompoundContextTransformInfoObjectConfig__new_4(p_abeClientInformation int64, p_transformInfoInterface int64, p_name int64, p_type int64) int64 {
	CompoundContextTransformInfoObjectConfig__clinit()
	var this int64 = jnew(jcid_CompoundContextTransformInfoObjectConfig, jsize_CompoundContextTransformInfoObjectConfig)
	_ = this
	CompoundContextTransformInfoObjectConfig__init_4(this, p_abeClientInformation, p_transformInfoInterface, p_name, p_type)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CompoundContextTransformInfoObjectConfig__m_get_0(this int64) int64 {
	var l_storeName int64 = jm_getStoreName_0(jm_getTransformInfoInterface_0(this))
	_ = l_storeName
	if (jexc != 0) {
		return 0
	}
	var l_httpTransformInfoInterface int64 = jm_getTransformInfoInterface_0(this)
	_ = l_httpTransformInfoInterface
	if (jexc != 0) {
		return 0
	}
	var l_templateNameOverride int64 = jm_getNonNull_1__hO(StringUtil__s_getInstance_0(), jm_get_1__hS(jm_getPropertiesHashMap_0(l_httpTransformInfoInterface), jgetf_PARTIAL(TransformInfoData__s_getInstance_0())))
	_ = l_templateNameOverride
	if (jexc != 0) {
		return 0
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_storeName)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_templateNameOverride)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_SPACE(CommonSeps__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, RootTransformInfoData__sget_NAME())
	if (jexc != 0) {
		return 0
	}
	var l_rootComponentInterface int64 = jm_getInstance_3__hUSU(TransformFactory__s_getInstance_0(), CompoundContextTransformInfoObjectConfig__uget_abeClientInformation(this), jm_toString_0(l_stringBuffer), jm_getTransformInfoInterface_0(this))
	_ = l_rootComponentInterface
	if (jexc != 0) {
		return 0
	}
	var l_viewVector int64 = jm_getTransformDomNodes_0(this)
	_ = l_viewVector
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(CompoundContextTransformInfoObjectConfig__uget_logUtil(this), jr_concat(jr_literal(&jls_aa96c66c94fa, "Root View Called with: "), jr_strOfLong(jm_size_0(l_viewVector))), this, jr_literal(&jls_ac6938f8d5c6, "get(transformInfoInterface)"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_rootView int64 = jm_view_0(l_rootComponentInterface)
	_ = l_rootView
	if (jexc != 0) {
		return 0
	}
	var l_startXMLHeader int64 = jr_literal(&jls_6dcee711c4b3, "<xsl:text disable-output-escaping=\"yes\" ><![CDATA[")
	_ = l_startXMLHeader
	var l_endXMLHeader int64 = jr_literal(&jls_7af4bafc02d9, "]]></xsl:text>")
	_ = l_endXMLHeader
	var l_size int64 = jm_size_0(l_viewVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N73973 bool = true
		_ = jfirst_N73973
		for {
			if (!jfirst_N73973) {
				l_index = ji((l_index + 1))
			}
			jfirst_N73973 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_objectConfigTransformInfoDomNode int64 = jm_get_1__hI(l_viewVector, l_index)
			_ = l_objectConfigTransformInfoDomNode
			if (jexc != 0) {
				break
			}
			var l_templateKey int64 = jm_getReplaceKey_0(l_objectConfigTransformInfoDomNode)
			_ = l_templateKey
			if (jexc != 0) {
				break
			}
			var l_componentInterface int64 = jm_getInstance_3__hUSU(TransformFactory__s_getInstance_0(), CompoundContextTransformInfoObjectConfig__uget_abeClientInformation(this), jm_getName_0(jm_getTransformInfoInterface_0(l_objectConfigTransformInfoDomNode)), jm_getTransformInfoInterface_0(this))
			_ = l_componentInterface
			if (jexc != 0) {
				break
			}
			var l_replacementViewString int64 = jm_view_0(l_componentInterface)
			_ = l_replacementViewString
			if (jexc != 0) {
				break
			}
			l_replacementViewString = DocumentToNode__s_convertDocumentToNodeString_1__hS(l_replacementViewString)
			if (jexc != 0) {
				break
			}
			jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_startXMLHeader)
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_replacementViewString)
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_endXMLHeader)
			if (jexc != 0) {
				break
			}
			var l_templateValue int64 = jm_toString_0(l_stringBuffer)
			_ = l_templateValue
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_a0395e6b98e2, "Replacing: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_templateKey)
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_77657f9bf9a8, " with "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_templateValue)
				if (jexc != 0) {
					break
				}
				jm_putF_3__hSOS(CompoundContextTransformInfoObjectConfig__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_bf4510ae7a07, "get()"))
				if (jexc != 0) {
					break
				}
			}
			var l_replace int64 = Replace__new_2(l_templateKey, l_templateValue)
			_ = l_replace
			if (jexc != 0) {
				break
			}
			l_rootView = jm_all_1__hS(l_replace, l_rootView)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(CompoundContextTransformInfoObjectConfig__uget_logUtil(this), jr_concat(jr_literal(&jls_e7cfcec0f24e, "End: Result of a compound view: "), l_rootView), this, jr_literal(&jls_bf4510ae7a07, "get()"))
		if (jexc != 0) {
			return 0
		}
	}
	return l_rootView
	return 0
	return 0
}
func CompoundContextTransformInfoObjectConfig__m_createInputStream_0(this int64) int64 {
	var l_completeTemplateViewBytes int64 = jm_getBytes_0(jm_get_0(this))
	_ = l_completeTemplateViewBytes
	if (jexc != 0) {
		return 0
	}
	var l_bais int64 = ByteArrayInputStream__new_1(l_completeTemplateViewBytes)
	_ = l_bais
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(CompoundContextTransformInfoObjectConfig__uget_logUtil(this), jr_concat(jr_literal(&jls_40fd7bcd4bd1, "Template: "), jm_toString_0(jr_newString1(l_completeTemplateViewBytes))), this, jr_literal(&jls_338be9707f25, "createInputStream()"))
		if (jexc != 0) {
			return 0
		}
	}
	return l_bais
	return 0
	return 0
}
var jls_aa96c66c94fa int64 = 0
var jls_ac6938f8d5c6 int64 = 0
var jls_6dcee711c4b3 int64 = 0
var jls_7af4bafc02d9 int64 = 0
var jls_a0395e6b98e2 int64 = 0
var jls_77657f9bf9a8 int64 = 0
var jls_bf4510ae7a07 int64 = 0
var jls_e7cfcec0f24e int64 = 0
var jls_40fd7bcd4bd1 int64 = 0
var jls_338be9707f25 int64 = 0

