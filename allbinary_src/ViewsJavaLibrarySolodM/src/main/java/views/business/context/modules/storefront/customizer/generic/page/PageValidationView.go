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
// jpackage views.business.context.modules.storefront.customizer.generic.page
// jclass PageValidationView extends PageView implements ValidationComponentInterface
// jfield PageValidationView logUtil
var PageValidationView__sinit int64 = 0
func PageValidationView__clinit() int64 {
	if (PageValidationView__sinit != 0) {
		return 0
	}
	PageValidationView__sinit = 1
	PageView__clinit()
	return 0
	return 0
}
func PageValidationView__initFields(this int64) int64 {
	PageValidationView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PageValidationView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	PageView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	PageValidationView__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(PageValidationView__uget_logUtil(this), jr_concat(jr_literal(&jls_95d0474112b5, "View Name: "), jm_getName_0(l_transformInfoInterface)), this, jr_literal(&jls_29e5a6ba670c, "PageViewValidation()"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func PageValidationView__new_1(p_transformInfoInterface int64) int64 {
	PageValidationView__clinit()
	var this int64 = jnew(jcid_PageValidationView, jsize_PageValidationView)
	_ = this
	PageValidationView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PageValidationView__m_isValid_0(this int64) int64 {
	for {
		var l_isValid int64 = 1
		_ = l_isValid
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PageValidationView__uget_logUtil(this), jgetf_START(PageValidationView__uget_commonStrings(this)), this, jgetf_IS_VALID(PageValidationView__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		var l_transformInfoEntityInterface int64 = TransformInfoEntityBuilder__s_getInstance_0()
		_ = l_transformInfoEntityInterface
		if (jexc != 0) {
			break
		}
		var l_pageObjectConfigInterface int64 = jm_getObjectConfigInterface_0(jm_getTransformInfoInterface_0(this))
		_ = l_pageObjectConfigInterface
		if (jexc != 0) {
			break
		}
		var l_allViewsToBeModifiedVector int64 = jm_getGroupTransforms_0(l_pageObjectConfigInterface)
		_ = l_allViewsToBeModifiedVector
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(PageValidationView__uget_logUtil(this), jr_concat(jr_literal(&jls_a9a6c4ee0988, "Views To Be Modified: "), jr_strOfLong(jm_size_0(l_allViewsToBeModifiedVector))), this, jr_literal(&jls_ac6938f8d5c6, "get(transformInfoInterface)"))
			if (jexc != 0) {
				break
			}
		}
		var l_size int64 = jm_size_0(l_allViewsToBeModifiedVector)
		_ = l_size
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N75764 bool = true
			_ = jfirst_N75764
			for {
				if (!jfirst_N75764) {
					l_index = ji((l_index + 1))
				}
				jfirst_N75764 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_transformInfoInterface int64 = jm_get_1__hI(l_allViewsToBeModifiedVector, l_index)
				_ = l_transformInfoInterface
				if (jexc != 0) {
					break
				}
				var l_viewNameOfViewToBeModified int64 = jm_getName_0(l_transformInfoInterface)
				_ = l_viewNameOfViewToBeModified
				if (jexc != 0) {
					break
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
					var l_stringBuffer int64 = StringMaker__new_0()
					_ = l_stringBuffer
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jm_getName_0(jm_getTransformInfoInterface_0(this)))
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
					jm_putF_3__hSOS(PageValidationView__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_aa15dcbfb86f, "insert()"))
					if (jexc != 0) {
						break
					}
				}
				var l_httpTransformInfoInterface int64 = jm_getTransformInfoInterface_0(this)
				_ = l_httpTransformInfoInterface
				if (jexc != 0) {
					break
				}
				var l_specifiedTransformInfoInterface int64 = jm_get_3__hSUU(l_transformInfoEntityInterface, l_viewNameOfViewToBeModified, jm_getPropertiesHashMap_0(l_httpTransformInfoInterface), jm_getPageContext_0(l_httpTransformInfoInterface))
				_ = l_specifiedTransformInfoInterface
				if (jexc != 0) {
					break
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
					var l_stringBuffer int64 = StringMaker__new_0()
					_ = l_stringBuffer
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jm_getName_0(jm_getTransformInfoInterface_0(this)))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_literal(&jls_cdec59fe5d78, " is adding data to view: "))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, l_viewNameOfViewToBeModified)
					if (jexc != 0) {
						break
					}
					jm_putF_3__hSOS(PageValidationView__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_aa15dcbfb86f, "insert()"))
					if (jexc != 0) {
						break
					}
				}
				var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
				_ = l_hashMap
				if (jexc != 0) {
					break
				}
				var l_title int64 = jm_substring_1__hI(jm_getName_0(l_specifiedTransformInfoInterface), jm_length_0(jm_getStoreName_0(jm_getTransformInfoInterface_0(this))))
				_ = l_title
				if (jexc != 0) {
					break
				}
				if jt(jb((jm_compareTo_1__hS(l_title, jr_literal(&jls_29d21d3a0b24, "index")) == 0))) {
					jm_put_2__hSS(l_hashMap, jgetf_TEXT(TitleData__s_getInstance_0()), jr_concat(jm_getStoreName_0(jm_getTransformInfoInterface_0(this)), jr_literal(&jls_97d5de9276eb, " - Home Page")))
					if (jexc != 0) {
						break
					}
				} else {
					jm_put_2__hSS(l_hashMap, jgetf_TEXT(TitleData__s_getInstance_0()), jr_concat(jr_concat(jm_getStoreName_0(jm_getTransformInfoInterface_0(this)), jr_literal(&jls_e6ef4d1ad313, " -")), l_title))
					if (jexc != 0) {
						break
					}
				}
				var l_pageValidation int64 = PageValidation__new_1(l_hashMap)
				_ = l_pageValidation
				if (jexc != 0) {
					break
				}
				if jt(jb((jm_isValid_0(l_pageValidation) == 0))) {
					l_isValid = 0
				}
				if jt(jb((l_isValid == 1))) {
					var l_document int64 = DomDocumentHelper__s_create_0()
					_ = l_document
					if (jexc != 0) {
						break
					}
					jm_appendChild_1__hU(l_document, jm_toXmlNode_1__hO(l_pageValidation, l_document))
					if (jexc != 0) {
						break
					}
					var l_documentString int64 = XmlDocumentHelper__s_toString_1__hO(l_document)
					_ = l_documentString
					if (jexc != 0) {
						break
					}
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
						var l_stringBuffer int64 = StringMaker__new_0()
						_ = l_stringBuffer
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
						jm_putF_3__hSOS(PageValidationView__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_IS_VALID(PageValidationView__uget_commonStrings(this)))
						if (jexc != 0) {
							break
						}
					}
					jm_write_2__hOS(CustomizerUtil__s_getInstance_0(), l_specifiedTransformInfoInterface, l_documentString)
					if (jexc != 0) {
						break
					}
				}
			}
		}
		if (jexc != 0) {
			break
		}
		return l_isValid
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PageValidationView__uget_logUtil(this), jr_literal(&jls_bc0fab22a556, "Failed to validate"), this, jgetf_IS_VALID(PageValidationView__uget_commonStrings(this)), l_e)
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
func PageValidationView__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		var l_transformInfoEntityInterface int64 = TransformInfoEntityBuilder__s_getInstance_0()
		_ = l_transformInfoEntityInterface
		if (jexc != 0) {
			break
		}
		var l_objectConfig int64 = jm_getObjectConfigInterface_0(jm_getTransformInfoInterface_0(this))
		_ = l_objectConfig
		if (jexc != 0) {
			break
		}
		var l_httpTransformInfoInterface int64 = jm_getTransformInfoInterface_0(this)
		_ = l_httpTransformInfoInterface
		if (jexc != 0) {
			break
		}
		var l_allViewsToBeModifiedVector int64 = jm_getGroupTransforms_0(l_objectConfig)
		_ = l_allViewsToBeModifiedVector
		if (jexc != 0) {
			break
		}
		var l_size int64 = jm_size_0(l_allViewsToBeModifiedVector)
		_ = l_size
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N78122 bool = true
			_ = jfirst_N78122
			for {
				if (!jfirst_N78122) {
					l_index = ji((l_index + 1))
				}
				jfirst_N78122 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_transformInfoInterface int64 = jm_get_1__hI(l_allViewsToBeModifiedVector, l_index)
				_ = l_transformInfoInterface
				if (jexc != 0) {
					break
				}
				var l_viewNameOfViewToBeModified int64 = jm_getName_0(l_transformInfoInterface)
				_ = l_viewNameOfViewToBeModified
				if (jexc != 0) {
					break
				}
				var l_specifiedTransformInfoInterface int64 = jm_get_3__hSUU(l_transformInfoEntityInterface, l_viewNameOfViewToBeModified, jm_getPropertiesHashMap_0(l_httpTransformInfoInterface), jm_getPageContext_0(l_httpTransformInfoInterface))
				_ = l_specifiedTransformInfoInterface
				if (jexc != 0) {
					break
				}
				var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
				_ = l_hashMap
				if (jexc != 0) {
					break
				}
				var l_title int64 = jm_substring_1__hI(jm_getName_0(l_specifiedTransformInfoInterface), jm_length_0(jm_getStoreName_0(jm_getTransformInfoInterface_0(this))))
				_ = l_title
				if (jexc != 0) {
					break
				}
				if jt(jb((jm_compareTo_1__hS(l_title, jr_literal(&jls_29d21d3a0b24, "index")) == 0))) {
					jm_put_2__hSS(l_hashMap, jgetf_TEXT(TitleData__s_getInstance_0()), jr_concat(jm_getStoreName_0(jm_getTransformInfoInterface_0(this)), jr_literal(&jls_97d5de9276eb, " - Home Page")))
					if (jexc != 0) {
						break
					}
				} else {
					jm_put_2__hSS(l_hashMap, jgetf_TEXT(TitleData__s_getInstance_0()), jr_concat(jr_concat(jm_getStoreName_0(jm_getTransformInfoInterface_0(this)), jr_literal(&jls_e6ef4d1ad313, " -")), l_title))
					if (jexc != 0) {
						break
					}
				}
				var l_pageValidation int64 = PageValidation__new_1(l_hashMap)
				_ = l_pageValidation
				if (jexc != 0) {
					break
				}
				if jt(jb((jm_isValid_0(l_pageValidation) == 0))) {
					jm_append_1__hS(l_stringBuffer, jr_concat(jr_literal(&jls_1da217419c8f, "TransformInfo Name for PageValidation:"), jm_getName_0(l_specifiedTransformInfoInterface)))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_concat(jr_literal(&jls_f55f2862f100, "PageValidation:"), jr_strOf(l_hashMap)))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_stringBuffer, jr_concat(jr_literal(&jls_0eb165f1baf8, "PageValidation Info:"), jr_strOf(jm_validationInfo_0(l_pageValidation))))
					if (jexc != 0) {
						break
					}
				}
			}
		}
		if (jexc != 0) {
			break
		}
		return jm_toString_0(l_stringBuffer)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(PageValidationView__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_literal(&jls_deba7746077a, "An auto generated page name was invalid.")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PageValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func PageValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func PageValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return PageView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_95d0474112b5 int64 = 0
var jls_29e5a6ba670c int64 = 0
var jls_a9a6c4ee0988 int64 = 0
var jls_ac6938f8d5c6 int64 = 0
var jls_815492daceeb int64 = 0
var jls_aa15dcbfb86f int64 = 0
var jls_cdec59fe5d78 int64 = 0
var jls_29d21d3a0b24 int64 = 0
var jls_97d5de9276eb int64 = 0
var jls_e6ef4d1ad313 int64 = 0
var jls_a522688443cf int64 = 0
var jls_5547e9906be9 int64 = 0
var jls_bc0fab22a556 int64 = 0
var jls_1da217419c8f int64 = 0
var jls_f55f2862f100 int64 = 0
var jls_0eb165f1baf8 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_deba7746077a int64 = 0

