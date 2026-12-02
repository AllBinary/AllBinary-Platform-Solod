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
// jpackage org.allbinary.logic.visual.theme
// jclass ThemeValidation extends Object implements ThemeInterface ValidationInterface DomNodeInterface CompositeTransformInfoInterface
// jfield ThemeValidation logUtil commonStrings transformInfoInterface styleValidationInterface themeName themePreviewImageName webAppAbPath categoryAbPath fileAbPath
var ThemeValidation__sinit int64 = 0
func ThemeValidation__clinit() int64 {
	if (ThemeValidation__sinit != 0) {
		return 0
	}
	ThemeValidation__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ThemeValidation__initFields(this int64) int64 {
	ThemeValidation__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	ThemeValidation__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ThemeValidation__init_3(this int64, p_transformInfoInterface int64, p_cssStyleValidation int64, p_categoryThemePath int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_cssStyleValidation int64 = p_cssStyleValidation
	_ = l_cssStyleValidation
	var l_categoryThemePath int64 = p_categoryThemePath
	_ = l_categoryThemePath
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ThemeValidation__initFields(this)
	ThemeValidation__uset_transformInfoInterface(this, l_transformInfoInterface)
	var l_pathData int64 = AbPathData__s_getInstance_0()
	_ = l_pathData
	if (jexc != 0) {
		return 0
	}
	var l_pathUtil int64 = PathUtil__s_getInstance_0()
	_ = l_pathUtil
	if (jexc != 0) {
		return 0
	}
	ThemeValidation__uset_categoryAbPath(this, jm_removeNameFromPath_1__hS(l_pathUtil, l_categoryThemePath))
	if (jexc != 0) {
		return 0
	}
	ThemeValidation__uset_themeName(this, jm_getNameFromPath_1__hS(l_pathData, l_categoryThemePath))
	if (jexc != 0) {
		return 0
	}
	ThemeValidation__uset_styleValidationInterface(this, l_cssStyleValidation)
	jm_init_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ThemeValidation__new_3(p_transformInfoInterface int64, p_cssStyleValidation int64, p_categoryThemePath int64) int64 {
	ThemeValidation__clinit()
	var this int64 = jnew(jcid_ThemeValidation, jsize_ThemeValidation)
	_ = this
	ThemeValidation__init_3(this, p_transformInfoInterface, p_cssStyleValidation, p_categoryThemePath)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ThemeValidation__init_2(this int64, p_transformInfoInterface int64, p_hashMap int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ThemeValidation__initFields(this)
	ThemeValidation__uset_transformInfoInterface(this, l_transformInfoInterface)
	var l_categoryThemeAbPath int64 = AbPath__new_2(jm_get_1__hS(l_hashMap, jgetf_PATH(ThemeData__s_getInstance_0())), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	_ = l_categoryThemeAbPath
	if (jexc != 0) {
		return 0
	}
	var l_pathData int64 = AbPathData__s_getInstance_0()
	_ = l_pathData
	if (jexc != 0) {
		return 0
	}
	var l_pathUtil int64 = PathUtil__s_getInstance_0()
	_ = l_pathUtil
	if (jexc != 0) {
		return 0
	}
	ThemeValidation__uset_categoryAbPath(this, jm_removeNameFromPath_1__hS(l_pathUtil, jm_toString_0(l_categoryThemeAbPath)))
	if (jexc != 0) {
		return 0
	}
	ThemeValidation__uset_themeName(this, jm_getNameFromPath_1__hS(l_pathData, jm_toString_0(l_categoryThemeAbPath)))
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ac1f22d2fe8d, "CategoryThemePath: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_toString_0(l_categoryThemeAbPath))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c1f37de4c56a, " & CategoryPath: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_toString_0(ThemeValidation__uget_categoryAbPath(this)))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_26872de8d0d4, " & ThemeName: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, ThemeValidation__uget_themeName(this))
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(ThemeValidation__uget_logUtil(this), jr_literal(&jls_33d8705c6ae4, "Http Request Constructor"), this, jm_toString_0(l_stringBuffer))
		if (jexc != 0) {
			return 0
		}
	}
	jm_init_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ThemeValidation__new_2(p_transformInfoInterface int64, p_hashMap int64) int64 {
	ThemeValidation__clinit()
	var this int64 = jnew(jcid_ThemeValidation, jsize_ThemeValidation)
	_ = this
	ThemeValidation__init_2(this, p_transformInfoInterface, p_hashMap)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ThemeValidation__init_b_2(this int64, p_storeThemeCategoryInterface int64, p_node int64) int64 {
	var l_storeThemeCategoryInterface int64 = p_storeThemeCategoryInterface
	_ = l_storeThemeCategoryInterface
	var l_node int64 = p_node
	_ = l_node
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ThemeValidation__initFields(this)
	ThemeValidation__uset_transformInfoInterface(this, jm_getTransformInfoInterface_0(l_storeThemeCategoryInterface))
	if (jexc != 0) {
		return 0
	}
	ThemeValidation__uset_categoryAbPath(this, jm_getPath_0(l_storeThemeCategoryInterface))
	if (jexc != 0) {
		return 0
	}
	var l_themeNameNode int64 = DomSearchHelper__s_getNode_2__hSU(jgetf_NAME(ThemeData__s_getInstance_0()), jm_getChildNodes_0(l_node))
	_ = l_themeNameNode
	if (jexc != 0) {
		return 0
	}
	var l_valueNode int64 = DomSearchHelper__s_getNode_2__hSU(DomData__sget_VALUE(), jm_getChildNodes_0(l_themeNameNode))
	_ = l_valueNode
	if (jexc != 0) {
		return 0
	}
	ThemeValidation__uset_themeName(this, DomNodeHelper__s_getTextNodeValue_1__hO(l_valueNode))
	if (jexc != 0) {
		return 0
	}
	var l_previewImageNameNode int64 = DomSearchHelper__s_getNode_2__hSU(jgetf_PREVIEW_IMAGE_NAME(ThemeData__s_getInstance_0()), jm_getChildNodes_0(l_node))
	_ = l_previewImageNameNode
	if (jexc != 0) {
		return 0
	}
	var l_previewImageNameValueNode int64 = DomSearchHelper__s_getNode_2__hSU(DomData__sget_VALUE(), jm_getChildNodes_0(l_previewImageNameNode))
	_ = l_previewImageNameValueNode
	if (jexc != 0) {
		return 0
	}
	ThemeValidation__uset_themePreviewImageName(this, DomNodeHelper__s_getTextNodeValue_1__hO(l_previewImageNameValueNode))
	if (jexc != 0) {
		return 0
	}
	ThemeValidation__uset_webAppAbPath(this, jm_getWebAppPath_0(l_storeThemeCategoryInterface))
	if (jexc != 0) {
		return 0
	}
	jm_init_1__hO(this, l_storeThemeCategoryInterface)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ThemeValidation__new_b_2(p_storeThemeCategoryInterface int64, p_node int64) int64 {
	ThemeValidation__clinit()
	var this int64 = jnew(jcid_ThemeValidation, jsize_ThemeValidation)
	_ = this
	ThemeValidation__init_b_2(this, p_storeThemeCategoryInterface, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ThemeValidation__m_init_0(this int64) int64 {
	var l_categoryFactoryInterface int64 = StoreThemeCategoryFactory__new_1(jm_getTransformInfoInterface_0(this))
	_ = l_categoryFactoryInterface
	if (jexc != 0) {
		return 0
	}
	var l_categoryLoaderInterface int64 = CategoryLoaderFactory__s_getInstance_1__hO(l_categoryFactoryInterface)
	_ = l_categoryLoaderInterface
	if (jexc != 0) {
		return 0
	}
	var l_rootStoreThemeCategoryInterface int64 = jm_getRootInstance_0(l_categoryFactoryInterface)
	_ = l_rootStoreThemeCategoryInterface
	if (jexc != 0) {
		return 0
	}
	jm_init_1__hO(this, l_rootStoreThemeCategoryInterface)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ThemeValidation__m_init_1__pO(this int64, p_storeThemeCategoryInterface int64) int64 {
	var l_storeThemeCategoryInterface int64 = p_storeThemeCategoryInterface
	_ = l_storeThemeCategoryInterface
	ThemeValidation__uset_fileAbPath(this, AbPath__new_2(jr_concat(jm_toString_0(jm_getRootFilePath_0(l_storeThemeCategoryInterface)), jm_toString_0(ThemeValidation__uget_categoryAbPath(this))), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	ThemeValidation__uset_webAppAbPath(this, jm_getWebAppPath_0(l_storeThemeCategoryInterface))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ThemeValidation__m_getTransformInfoInterface_0(this int64) int64 {
	return ThemeValidation__uget_transformInfoInterface(this)
	return 0
	return 0
}
func ThemeValidation__m_getName_0(this int64) int64 {
	return ThemeValidation__uget_themeName(this)
	return 0
	return 0
}
func ThemeValidation__m_getPreviewImageName_0(this int64) int64 {
	return ThemeValidation__uget_themePreviewImageName(this)
	return 0
	return 0
}
func ThemeValidation__m_getPreviewImagePath_0(this int64) int64 {
	return jr_concat(jm_toString_0(ThemeValidation__uget_webAppAbPath(this)), jm_toString_0(ThemeValidation__uget_categoryAbPath(this)))
	return 0
	return 0
}
func ThemeValidation__m_getPath_0(this int64) int64 {
	return jm_toString_0(ThemeValidation__uget_categoryAbPath(this))
	return 0
	return 0
}
func ThemeValidation__m_getCssStyleValidation_0(this int64) int64 {
	if jt(jb((ThemeValidation__uget_styleValidationInterface(this) == 0))) {
		var l_cssStyleFileAbPath int64 = AbPath__new_2(jm_toString_0(ThemeValidation__uget_fileAbPath(this)), jr_concat(jr_concat(ThemeValidation__uget_themeName(this), jgetf_EXTENSION_SEP(AbPathData__s_getInstance_0())), jgetf_UNCRYPTED_EXTENSION(CategoryData__s_getInstance_0())))
		_ = l_cssStyleFileAbPath
		if (jexc != 0) {
			return 0
		}
		var l_cryptFileReader int64 = CryptFileReader__new_2(jgetf_UNCRYPTED_EXTENSION(CategoryData__s_getInstance_0()), jgetf_ENCRYPTED_EXTENSION(CategoryData__s_getInstance_0()))
		_ = l_cryptFileReader
		if (jexc != 0) {
			return 0
		}
		var l_document int64 = DomDocumentHelper__s_create_1__hU(jm_get_1__hO(l_cryptFileReader, l_cssStyleFileAbPath))
		_ = l_document
		if (jexc != 0) {
			return 0
		}
		ThemeValidation__uset_styleValidationInterface(this, CssStyleValidation__new_1(l_document))
		if (jexc != 0) {
			return 0
		}
	}
	return ThemeValidation__uget_styleValidationInterface(this)
	return 0
	return 0
}
func ThemeValidation__m_isValid_0(this int64) int64 {
	for {
		var l_isValid int64 = 1
		_ = l_isValid
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(ThemeValidation__uget_logUtil(this), jgetf_START(ThemeValidation__uget_commonStrings(this)), this, jgetf_IS_VALID(ThemeValidation__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidRequired_3__hSII(StringValidationUtil__s_getInstance_0(), jm_toString_0(ThemeValidation__uget_categoryAbPath(this)), AbSqlData__sget_MINSTRING(), AbSqlData__sget_MAXSTRING()))) {
			l_isValid = 0
		}
		if jt(jnot(jm_isValidRequired_3__hSII(StringValidationUtil__s_getInstance_0(), ThemeValidation__uget_themeName(this), AbSqlData__sget_MINSTRING(), AbSqlData__sget_MAXSTRING()))) {
			l_isValid = 0
		}
		if jt(jnot(jm_booleanValue_0(jm_isValid_0(jm_getCssStyleValidation_0(this))))) {
			l_isValid = 0
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(ThemeValidation__uget_logUtil(this), jr_concat(jr_literal(&jls_b16cac5d7499, "End: "), jr_strOf(l_isValid)), this, jgetf_IS_VALID(ThemeValidation__uget_commonStrings(this)))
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(ThemeValidation__uget_logUtil(this), jr_literal(&jls_802081ef9e75, "Failed to validate form"), this, jgetf_IS_VALID(ThemeValidation__uget_commonStrings(this)), l_e)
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
func ThemeValidation__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c65cbb82f1ca, "Theme Validation Error"))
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
			jm_put_4__hSOSU(ThemeValidation__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_literal(&jls_fe2bbede6208, "Error Validating Form")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ThemeValidation__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func ThemeValidation__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func ThemeValidation__m_getKey_0(this int64) int64 {
	return jm_getName_0(this)
	return 0
	return 0
}
func ThemeValidation__m_toVector_0(this int64) int64 {
	var l_vector int64 = BasicArrayListD__new_0()
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_vector, jm_getName_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(l_vector, jm_getPath_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(l_vector, jm_getPreviewImageName_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(l_vector, jm_getPreviewImagePath_0(this))
	if (jexc != 0) {
		return 0
	}
	return l_vector
	return 0
	return 0
}
func ThemeValidation__m_toHashMap_0(this int64) int64 {
	var l_themeData int64 = ThemeData__s_getInstance_0()
	_ = l_themeData
	if (jexc != 0) {
		return 0
	}
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_NAME(l_themeData), jm_getName_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSO(l_hashMap, jgetf_PATH(l_themeData), jm_getPath_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSO(l_hashMap, jgetf_PREVIEW_IMAGE_NAME(l_themeData), jm_getPreviewImageName_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSO(l_hashMap, jgetf_PREVIEW_IMAGE_PATH(l_themeData), jm_getPreviewImagePath_0(this))
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func ThemeValidation__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_node int64 = ModDomHelper__s_createNameValueNodes_3__hOSO(l_document, jgetf_NAME(ThemeData__s_getInstance_0()), jm_toHashMap_0(this))
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_domNodeInterface int64 = jm_getCssStyleValidation_0(this)
	_ = l_domNodeInterface
	if (jexc != 0) {
		return 0
	}
	jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(l_domNodeInterface, l_document))
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
var jls_ac1f22d2fe8d int64 = 0
var jls_c1f37de4c56a int64 = 0
var jls_26872de8d0d4 int64 = 0
var jls_33d8705c6ae4 int64 = 0
var jls_b16cac5d7499 int64 = 0
var jls_802081ef9e75 int64 = 0
var jls_c65cbb82f1ca int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_fe2bbede6208 int64 = 0

