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
// jpackage views.business.context.modules.storefront.customizer
// jclass CustomizerUtil extends Object
// jfield CustomizerUtil logUtil
var CustomizerUtil__sinit int64 = 0
var CustomizerUtil__sv_instance int64 = 0
func CustomizerUtil__sget_instance() int64 {
	CustomizerUtil__clinit()
	return CustomizerUtil__sv_instance
	return 0
}
func CustomizerUtil__sset_instance(v int64) int64 {
	CustomizerUtil__clinit()
	CustomizerUtil__sv_instance = v
	return v
	return 0
}
func CustomizerUtil__clinit() int64 {
	if (CustomizerUtil__sinit != 0) {
		return 0
	}
	CustomizerUtil__sinit = 1
	Object__clinit()
	CustomizerUtil__sv_instance = CustomizerUtil__new_0()
	return 0
	return 0
}
func CustomizerUtil__initFields(this int64) int64 {
	CustomizerUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CustomizerUtil__s_getInstance_0() int64 {
	CustomizerUtil__clinit()
	return CustomizerUtil__sget_instance()
	return 0
	return 0
}
func CustomizerUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CustomizerUtil__initFields(this)
	return 0
	return 0
}
func CustomizerUtil__new_0() int64 {
	CustomizerUtil__clinit()
	var this int64 = jnew(jcid_CustomizerUtil, jsize_CustomizerUtil)
	_ = this
	CustomizerUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CustomizerUtil__m_getTransformInfoInterfaceToCustomize_2__pOO(this int64, p_customizerTransformInfoInterface int64, p_transformInfoInterface int64) int64 {
	var l_customizerTransformInfoInterface int64 = p_customizerTransformInfoInterface
	_ = l_customizerTransformInfoInterface
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(CustomizerUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_95d0474112b5, "View Name: "), jm_getName_0(l_customizerTransformInfoInterface)), this, jr_literal(&jls_aa09def4a8cb, "getTransformInfoInterfaceToCustomize()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_transformInfoEntityInterface int64 = TransformInfoEntityBuilder__s_getInstance_0()
	_ = l_transformInfoEntityInterface
	if (jexc != 0) {
		return 0
	}
	var l_viewName int64 = jm_getName_0(l_transformInfoInterface)
	_ = l_viewName
	if (jexc != 0) {
		return 0
	}
	var l_httpTransformInfoInterface int64 = l_customizerTransformInfoInterface
	_ = l_httpTransformInfoInterface
	var l_customizedTransformInfoInterface int64 = jm_get_3__hSUU(l_transformInfoEntityInterface, l_viewName, jm_getPropertiesHashMap_0(l_httpTransformInfoInterface), jm_getPageContext_0(l_httpTransformInfoInterface))
	_ = l_customizedTransformInfoInterface
	if (jexc != 0) {
		return 0
	}
	return l_customizedTransformInfoInterface
	return 0
	return 0
}
func CustomizerUtil__m_getTransformInfoObjectConfigComponentNodesToCustomize_2__pOO(this int64, p_customizerTransformInfoInterface int64, p_transformInfoInterface int64) int64 {
	var l_customizerTransformInfoInterface int64 = p_customizerTransformInfoInterface
	_ = l_customizerTransformInfoInterface
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(CustomizerUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_95d0474112b5, "View Name: "), jm_getName_0(l_customizerTransformInfoInterface)), this, jr_literal(&jls_1aa338d8b19d, "getTransformInfoObjectConfigComponentNodesToCustomize()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_transformInfoEntityInterface int64 = TransformInfoEntityBuilder__s_getInstance_0()
	_ = l_transformInfoEntityInterface
	if (jexc != 0) {
		return 0
	}
	var l_viewName int64 = jm_getName_0(l_transformInfoInterface)
	_ = l_viewName
	if (jexc != 0) {
		return 0
	}
	var l_httpTransformInfoInterface int64 = l_customizerTransformInfoInterface
	_ = l_httpTransformInfoInterface
	var l_customizedTransformInfoInterface int64 = jm_get_3__hSUU(l_transformInfoEntityInterface, l_viewName, jm_getPropertiesHashMap_0(l_httpTransformInfoInterface), jm_getPageContext_0(l_httpTransformInfoInterface))
	_ = l_customizedTransformInfoInterface
	if (jexc != 0) {
		return 0
	}
	return jm_getTransformInfoObjectConfigComponentNodes_1__hO(this, l_customizedTransformInfoInterface)
	return 0
	return 0
}
func CustomizerUtil__m_getTransformInfoObjectConfigComponentNodes_1__pO(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(CustomizerUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_95d0474112b5, "View Name: "), jm_getName_0(l_transformInfoInterface)), this, jr_literal(&jls_07ea1edaae90, "getTransformInfoObjectConfigComponentNodes()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_transformInfoObjectConfigInterface int64 = jm_getObjectConfigInterface_0(l_transformInfoInterface)
	_ = l_transformInfoObjectConfigInterface
	if (jexc != 0) {
		return 0
	}
	return jm_getTransforms_0(l_transformInfoObjectConfigInterface)
	return 0
	return 0
}
func CustomizerUtil__m_getTransformInfoObjectConfigGroupComponentNodes_1__pO(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(CustomizerUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_95d0474112b5, "View Name: "), jm_getName_0(l_transformInfoInterface)), this, jr_literal(&jls_07ea1edaae90, "getTransformInfoObjectConfigComponentNodes()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_transformInfoObjectConfigInterface int64 = jm_getObjectConfigInterface_0(l_transformInfoInterface)
	_ = l_transformInfoObjectConfigInterface
	if (jexc != 0) {
		return 0
	}
	return jm_getGroupTransforms_0(l_transformInfoObjectConfigInterface)
	return 0
	return 0
}
func CustomizerUtil__m_insert_2__pOO(this int64, p_transformInfoInterface int64, p_domNodeInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_domNodeInterface int64 = p_domNodeInterface
	_ = l_domNodeInterface
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(CustomizerUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_95d0474112b5, "View Name: "), jm_getName_0(l_transformInfoInterface)), this, jr_literal(&jls_aa15dcbfb86f, "insert()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_transformInfoEntityInterface int64 = TransformInfoEntityBuilder__s_getInstance_0()
	_ = l_transformInfoEntityInterface
	if (jexc != 0) {
		return 0
	}
	var l_allViewsToBeModified int64 = jm_getTransformInfoObjectConfigGroupComponentNodes_1__hO(this, l_transformInfoInterface)
	_ = l_allViewsToBeModified
	if (jexc != 0) {
		return 0
	}
	var l_document int64 = DomDocumentHelper__s_create_0()
	_ = l_document
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hU(l_document, jm_toXmlNode_1__hO(l_domNodeInterface, l_document))
	if (jexc != 0) {
		return 0
	}
	var l_documentString int64 = XmlDocumentHelper__s_toString_1__hO(l_document)
	_ = l_documentString
	if (jexc != 0) {
		return 0
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ad23a56de9f9, "Total Views For Modification: "))
		if (jexc != 0) {
			return 0
		}
		jm_appendint_1__hI(l_stringBuffer, jm_size_0(l_allViewsToBeModified))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_879eb04cb454, " New Xml/Data: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, l_documentString)
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(CustomizerUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_aa15dcbfb86f, "insert()"))
		if (jexc != 0) {
			return 0
		}
	}
	jm_setData_1__hS(l_transformInfoInterface, l_documentString)
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_allViewsToBeModified)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N75553 bool = true
		_ = jfirst_N75553
		for {
			if (!jfirst_N75553) {
				l_index = ji((l_index + 1))
			}
			jfirst_N75553 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_transformInfo int64 = jm_get_1__hI(l_allViewsToBeModified, l_index)
			_ = l_transformInfo
			if (jexc != 0) {
				break
			}
			var l_viewNameOfViewToBeModified int64 = jm_getName_0(l_transformInfo)
			_ = l_viewNameOfViewToBeModified
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jm_getName_0(l_transformInfoInterface))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_815492daceeb, " is modifying view: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_viewNameOfViewToBeModified)
				if (jexc != 0) {
					break
				}
				jm_putF_3__hSOS(CustomizerUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_aa15dcbfb86f, "insert()"))
				if (jexc != 0) {
					break
				}
			}
			var l_httpTransformInfoInterface int64 = l_transformInfoInterface
			_ = l_httpTransformInfoInterface
			var l_specifiedTransformInfoInterface int64 = jm_get_3__hSUU(l_transformInfoEntityInterface, l_viewNameOfViewToBeModified, jm_getPropertiesHashMap_0(l_httpTransformInfoInterface), jm_getPageContext_0(l_httpTransformInfoInterface))
			_ = l_specifiedTransformInfoInterface
			if (jexc != 0) {
				break
			}
			if jt(jb((l_specifiedTransformInfoInterface == 0))) {
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jm_getName_0(l_transformInfoInterface))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_9521f89d733e, " is unable to add data to view: "))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, l_viewNameOfViewToBeModified)
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_8d1219b051ff, " since it does not exist"))
					if (jexc != 0) {
						break
					}
					jm_putF_3__hSOS(CustomizerUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_aa15dcbfb86f, "insert()"))
					if (jexc != 0) {
						break
					}
				}
			} else {
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(CustomizerUtil__uget_logUtil(this), jr_concat(jr_concat(jm_getName_0(l_transformInfoInterface), jr_literal(&jls_cdec59fe5d78, " is adding data to view: ")), l_viewNameOfViewToBeModified), this, jr_literal(&jls_aa15dcbfb86f, "insert()"))
					if (jexc != 0) {
						break
					}
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, l_viewNameOfViewToBeModified)
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_a522688443cf, " is changing data in "))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jm_toString_0(jm_getDataFilePath_0(l_specifiedTransformInfoInterface)))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5547e9906be9, " to the following data:\x0a"))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, l_documentString)
					if (jexc != 0) {
						break
					}
					jm_putF_3__hSOS(CustomizerUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_aa15dcbfb86f, "insert()"))
					if (jexc != 0) {
						break
					}
				}
				jm_write_2__hOS(this, l_specifiedTransformInfoInterface, l_documentString)
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CustomizerUtil__m_write_2__pOS(this int64, p_specifiedTransformInfoInterface int64, p_documentString int64) int64 {
	var l_specifiedTransformInfoInterface int64 = p_specifiedTransformInfoInterface
	_ = l_specifiedTransformInfoInterface
	var l_documentString int64 = p_documentString
	_ = l_documentString
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(CustomizerUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_95d0474112b5, "View Name: "), jm_getName_0(l_specifiedTransformInfoInterface)), this, jr_literal(&jls_68f420e53deb, "write()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_transformInfoEntityInterface int64 = TransformInfoEntityBuilder__s_getInstance_0()
	_ = l_transformInfoEntityInterface
	if (jexc != 0) {
		return 0
	}
	jm_setData_1__hS(l_specifiedTransformInfoInterface, l_documentString)
	if (jexc != 0) {
		return 0
	}
	jm_update_1__hU(l_transformInfoEntityInterface, jm_toHashMap_0(l_specifiedTransformInfoInterface))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CustomizerUtil__m_getViewDataForComponentsInObjectConfig_1__pO(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(CustomizerUtil__uget_logUtil(this), jr_concat(jr_literal(&jls_95d0474112b5, "View Name: "), jm_getName_0(l_transformInfoInterface)), this, jr_literal(&jls_f68fd13f6ba3, "getViewDataForComponentsInObjectConfig()"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_transformInfoObjectConfigInterface int64 = jm_getObjectConfigInterface_0(l_transformInfoInterface)
	_ = l_transformInfoObjectConfigInterface
	if (jexc != 0) {
		return 0
	}
	var l_allViewsToBeModified int64 = jm_getGroupTransforms_0(l_transformInfoObjectConfigInterface)
	_ = l_allViewsToBeModified
	if (jexc != 0) {
		return 0
	}
	var l_transformInfoEntityInterface int64 = TransformInfoEntityBuilder__s_getInstance_0()
	_ = l_transformInfoEntityInterface
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_allViewsToBeModified)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N77610 bool = true
		_ = jfirst_N77610
		for {
			if (!jfirst_N77610) {
				l_index = ji((l_index + 1))
			}
			jfirst_N77610 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_nextTransformInfoInterface int64 = jm_get_1__hI(l_allViewsToBeModified, l_index)
			_ = l_nextTransformInfoInterface
			if (jexc != 0) {
				break
			}
			var l_viewNameOfViewToBeModified int64 = jm_getName_0(l_nextTransformInfoInterface)
			_ = l_viewNameOfViewToBeModified
			if (jexc != 0) {
				break
			}
			var l_httpTransformInfoInterface int64 = l_transformInfoInterface
			_ = l_httpTransformInfoInterface
			var l_specifiedTransformInfoInterface int64 = jm_get_3__hSUU(l_transformInfoEntityInterface, l_viewNameOfViewToBeModified, jm_getPropertiesHashMap_0(l_httpTransformInfoInterface), jm_getPageContext_0(l_httpTransformInfoInterface))
			_ = l_specifiedTransformInfoInterface
			if (jexc != 0) {
				break
			}
			return jm_getDataDocument_0(l_specifiedTransformInfoInterface)
		}
	}
	if (jexc != 0) {
		return 0
	}
	jthrow(Exception__new_1(jr_literal(&jls_b3e14ab8ce9c, "No Components Specified in ObjectConfig")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_95d0474112b5 int64 = 0
var jls_aa09def4a8cb int64 = 0
var jls_1aa338d8b19d int64 = 0
var jls_07ea1edaae90 int64 = 0
var jls_aa15dcbfb86f int64 = 0
var jls_ad23a56de9f9 int64 = 0
var jls_879eb04cb454 int64 = 0
var jls_815492daceeb int64 = 0
var jls_9521f89d733e int64 = 0
var jls_8d1219b051ff int64 = 0
var jls_cdec59fe5d78 int64 = 0
var jls_a522688443cf int64 = 0
var jls_5547e9906be9 int64 = 0
var jls_68f420e53deb int64 = 0
var jls_f68fd13f6ba3 int64 = 0
var jls_b3e14ab8ce9c int64 = 0

