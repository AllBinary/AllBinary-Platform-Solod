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
// jpackage views.business.context.modules.storefront.customizer.template
// jclass InsertCustomizerValidationView extends HttpStoreComponentView implements ValidationComponentInterface
// jfield InsertCustomizerValidationView logUtil viewName
var InsertCustomizerValidationView__sinit int64 = 0
func InsertCustomizerValidationView__clinit() int64 {
	if (InsertCustomizerValidationView__sinit != 0) {
		return 0
	}
	InsertCustomizerValidationView__sinit = 1
	HttpStoreComponentView__clinit()
	return 0
	return 0
}
func InsertCustomizerValidationView__initFields(this int64) int64 {
	InsertCustomizerValidationView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InsertCustomizerValidationView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	HttpStoreComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	InsertCustomizerValidationView__initFields(this)
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(InsertCustomizerValidationView__uget_logUtil(this), jr_concat(jr_literal(&jls_95d0474112b5, "View Name: "), jm_getName_0(l_transformInfoInterface)), this, jgetf_CONSTRUCTOR(InsertCustomizerValidationView__uget_commonStrings(this)))
		if (jexc != 0) {
			return 0
		}
	}
	var l_requestHashMap int64 = jm_toHashMap_0(RequestParams__new_1(jm_getPageContext_0(this)))
	_ = l_requestHashMap
	if (jexc != 0) {
		return 0
	}
	InsertCustomizerValidationView__uset_viewName(this, jm_get_1__hS(l_requestHashMap, jgetf_NAME(TransformInfoData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InsertCustomizerValidationView__new_1(p_transformInfoInterface int64) int64 {
	InsertCustomizerValidationView__clinit()
	var this int64 = jnew(jcid_InsertCustomizerValidationView, jsize_InsertCustomizerValidationView)
	_ = this
	InsertCustomizerValidationView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InsertCustomizerValidationView__m_isValid_0(this int64) int64 {
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(InsertCustomizerValidationView__uget_logUtil(this), jr_literal(&jls_b7bc1a36a551, "Started Validation"), this, jgetf_IS_VALID(InsertCustomizerValidationView__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		var l_isValid int64 = 1
		_ = l_isValid
		if jt(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), InsertCustomizerValidationView__uget_viewName(this))) {
			l_isValid = 0
		} else {
			var l_objectConfig int64 = NoTemplateTransformInfoObjectConfig__new_2(jm_getTransformInfoInterface_0(this), jm_toXmlDoc_0(jm_getObjectConfigInterface_0(jm_getTransformInfoInterface_0(this))))
			_ = l_objectConfig
			if (jexc != 0) {
				break
			}
			var l_componentVector int64 = jm_getGroupTransforms_0(l_objectConfig)
			_ = l_componentVector
			if (jexc != 0) {
				break
			}
			var l_size int64 = jm_size_0(l_componentVector)
			_ = l_size
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				var l_stringBuffer int64 = StringMaker__new_0()
				_ = l_stringBuffer
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_95c273230275, "Pointing "))
				if (jexc != 0) {
					break
				}
				jm_appendint_1__hI(l_stringBuffer, jm_size_0(l_componentVector))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_22dbff448e88, " Components"))
				if (jexc != 0) {
					break
				}
				jm_putF_3__hSOS(InsertCustomizerValidationView__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_IS_VALID(InsertCustomizerValidationView__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N73667 bool = true
				_ = jfirst_N73667
				for {
					if (!jfirst_N73667) {
						l_index = ji((l_index + 1))
					}
					jfirst_N73667 = false
					if (!jt(jb((l_index < l_size)))) {
						break
					}
					var l_transformInfo int64 = jm_get_1__hI(l_componentVector, l_index)
					_ = l_transformInfo
					if (jexc != 0) {
						break
					}
					var l_transformInfoName int64 = jm_getName_0(l_transformInfo)
					_ = l_transformInfoName
					if (jexc != 0) {
						break
					}
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
						jm_putF_3__hSOS(InsertCustomizerValidationView__uget_logUtil(this), jr_concat(jr_literal(&jls_0f0453bd5bef, "Setting Template Component with ViewName: "), l_transformInfoName), this, jgetf_IS_VALID(InsertCustomizerValidationView__uget_commonStrings(this)))
						if (jexc != 0) {
							break
						}
					}
					var l_componentInterface int64 = jm_getInstance_3__hUSO(TransformFactory__s_getInstance_0(), InsertCustomizerValidationView__uget_abeClientInformation(this), l_transformInfoName, jm_getTransformInfoInterface_0(this))
					_ = l_componentInterface
					if (jexc != 0) {
						break
					}
					var l_templateViewObjectConfig int64 = InsertTemplateCustomizerTransformInfoObjectConfig__new_2(jm_getTransformInfoInterface_0(l_componentInterface), jm_toXmlDoc_0(jm_getObjectConfigInterface_0(jm_getTransformInfoInterface_0(l_componentInterface))))
					_ = l_templateViewObjectConfig
					if (jexc != 0) {
						break
					}
					var l_storeName int64 = jm_getStoreName_0(jm_getTransformInfoInterface_0(this))
					_ = l_storeName
					if (jexc != 0) {
						break
					}
					var l_endIndex int64 = ji((jm_indexOf_1__hS(InsertCustomizerValidationView__uget_viewName(this), l_storeName) + jm_length_0(l_storeName)))
					_ = l_endIndex
					if (jexc != 0) {
						break
					}
					var l_storePrepend int64 = jm_substring_2__hII(InsertCustomizerValidationView__uget_viewName(this), 0, l_endIndex)
					_ = l_storePrepend
					if (jexc != 0) {
						break
					}
					var l_viewNamePostfix int64 = jm_substring_2__hII(InsertCustomizerValidationView__uget_viewName(this), l_endIndex, jm_length_0(InsertCustomizerValidationView__uget_viewName(this)))
					_ = l_viewNamePostfix
					if (jexc != 0) {
						break
					}
					var l_newViewNameStringBuffer int64 = StringMaker__new_0()
					_ = l_newViewNameStringBuffer
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_newViewNameStringBuffer, l_storePrepend)
					if (jexc != 0) {
						break
					}
					var l_commonSeps int64 = CommonSeps__s_getInstance_0()
					_ = l_commonSeps
					if (jexc != 0) {
						break
					}
					var l_transformInfosData int64 = TransformInfosData__s_getInstance_0()
					_ = l_transformInfosData
					if (jexc != 0) {
						break
					}
					if jt(jb((jm_indexOf_1__hS(l_transformInfoName, jgetf_SMALL_PREVIEW(l_transformInfosData)) >= 0))) {
						jm_append_1__hS(l_newViewNameStringBuffer, jgetf_SPACE(l_commonSeps))
						if (jexc != 0) {
							break
						}
						jm_append_1__hS(l_newViewNameStringBuffer, jgetf_SMALL_PREVIEW(l_transformInfosData))
						if (jexc != 0) {
							break
						}
					} else if jt(jb((jm_indexOf_1__hS(l_transformInfoName, jgetf_PREVIEW(l_transformInfosData)) >= 0))) {
						jm_append_1__hS(l_newViewNameStringBuffer, jgetf_SPACE(l_commonSeps))
						if (jexc != 0) {
							break
						}
						jm_append_1__hS(l_newViewNameStringBuffer, jgetf_PREVIEW(l_transformInfosData))
						if (jexc != 0) {
							break
						}
					}
					jm_append_1__hS(l_newViewNameStringBuffer, jgetf_SPACE(l_commonSeps))
					if (jexc != 0) {
						break
					}
					jm_append_1__hS(l_newViewNameStringBuffer, l_viewNamePostfix)
					if (jexc != 0) {
						break
					}
					if jt(jb((jm_indexOf_1__hS(l_transformInfoName, GeneratorTransformInfoData__sget_NAME()) >= 0))) {
						jm_append_1__hS(l_newViewNameStringBuffer, jgetf_SPACE(l_commonSeps))
						if (jexc != 0) {
							break
						}
						jm_append_1__hS(l_newViewNameStringBuffer, GeneratorTransformInfoData__sget_NAME())
						if (jexc != 0) {
							break
						}
					}
					var l_newViewName int64 = jm_toString_0(l_newViewNameStringBuffer)
					_ = l_newViewName
					if (jexc != 0) {
						break
					}
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
						var l_stringBuffer int64 = StringMaker__new_0()
						_ = l_stringBuffer
						if (jexc != 0) {
							break
						}
						jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d6ce6608f20a, "Template Component: "))
						if (jexc != 0) {
							break
						}
						jm_append_1__hS(l_stringBuffer, l_transformInfoName)
						if (jexc != 0) {
							break
						}
						jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b136283b6aaa, "\x0a Now Pointing To View Name: "))
						if (jexc != 0) {
							break
						}
						jm_append_1__hS(l_stringBuffer, l_newViewName)
						if (jexc != 0) {
							break
						}
						jm_putF_3__hSOS(InsertCustomizerValidationView__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_IS_VALID(InsertCustomizerValidationView__uget_commonStrings(this)))
						if (jexc != 0) {
							break
						}
					}
					jm_set_1__hS(l_templateViewObjectConfig, l_newViewName)
					if (jexc != 0) {
						break
					}
					if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
						var l_stringBuffer int64 = StringMaker__new_0()
						_ = l_stringBuffer
						if (jexc != 0) {
							break
						}
						jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d6ce6608f20a, "Template Component: "))
						if (jexc != 0) {
							break
						}
						jm_append_1__hS(l_stringBuffer, l_transformInfoName)
						if (jexc != 0) {
							break
						}
						jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2be59bcd3b19, "\x0a with ObjectConfig: "))
						if (jexc != 0) {
							break
						}
						jm_append_1__hS(l_stringBuffer, jm_toString_0(l_templateViewObjectConfig))
						if (jexc != 0) {
							break
						}
						jm_putF_3__hSOS(InsertCustomizerValidationView__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_IS_VALID(InsertCustomizerValidationView__uget_commonStrings(this)))
						if (jexc != 0) {
							break
						}
					}
					jm_setObjectConfigInterface_1__hO(jm_getTransformInfoInterface_0(l_componentInterface), l_templateViewObjectConfig)
					if (jexc != 0) {
						break
					}
					var l_updatedTransformInfoHashMap int64 = jm_toHashMap_0(jm_getTransformInfoInterface_0(l_componentInterface))
					_ = l_updatedTransformInfoHashMap
					if (jexc != 0) {
						break
					}
					jm_update_1__hO(TransformInfoEntityBuilder__s_getInstance_0(), l_updatedTransformInfoHashMap)
					if (jexc != 0) {
						break
					}
				}
			}
			if (jexc != 0) {
				break
			}
		}
		return l_isValid
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(InsertCustomizerValidationView__uget_logUtil(this), jr_literal(&jls_bc0fab22a556, "Failed to validate"), this, jgetf_IS_VALID(InsertCustomizerValidationView__uget_commonStrings(this)), l_e)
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
func InsertCustomizerValidationView__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b153e5714fc4, "Error: Template Name Is Empty."))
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
			jm_put_4__hSOSU(InsertCustomizerValidationView__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_literal(&jls_cdc5e5a235ba, "Error Getting Validation Info")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InsertCustomizerValidationView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func InsertCustomizerValidationView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func InsertCustomizerValidationView__m_view_0(this int64) int64 {
	return jm_view_1__hO(ValidationOnlyTempUtil__s_getInstance_0(), this)
	return 0
	return 0
}
func InsertCustomizerValidationView__m_getTransformInfoInterface_0(this int64) int64 {
	return HttpStoreComponentView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_95d0474112b5 int64 = 0
var jls_b7bc1a36a551 int64 = 0
var jls_95c273230275 int64 = 0
var jls_22dbff448e88 int64 = 0
var jls_0f0453bd5bef int64 = 0
var jls_d6ce6608f20a int64 = 0
var jls_b136283b6aaa int64 = 0
var jls_2be59bcd3b19 int64 = 0
var jls_bc0fab22a556 int64 = 0
var jls_b153e5714fc4 int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_cdc5e5a235ba int64 = 0

