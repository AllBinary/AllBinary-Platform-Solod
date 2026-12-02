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
// jpackage org.allbinary.logic.visual.transform.template.customizer.widgets.logo
// jclass LogoValidation extends Validation implements DomNodeInterface
// jfield LogoValidation logUtil logoFileItem logoAbPath logoFile isFile
var LogoValidation__sinit int64 = 0
func LogoValidation__clinit() int64 {
	if (LogoValidation__sinit != 0) {
		return 0
	}
	LogoValidation__sinit = 1
	Validation__clinit()
	return 0
	return 0
}
func LogoValidation__initFields(this int64) int64 {
	LogoValidation__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogoValidation__init_0(this int64) int64 {
	Validation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LogoValidation__initFields(this)
	LogoValidation__uset_isFile(this, 0)
	LogoValidation__uset_logoAbPath(this, 0)
	LogoValidation__uset_logoFile(this, 0)
	return 0
	return 0
}
func LogoValidation__new_0() int64 {
	LogoValidation__clinit()
	var this int64 = jnew(jcid_LogoValidation, jsize_LogoValidation)
	_ = this
	LogoValidation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LogoValidation__init_1(this int64, p_node int64) int64 {
	var l_node int64 = p_node
	_ = l_node
	Validation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LogoValidation__initFields(this)
	LogoValidation__uset_isFile(this, 0)
	LogoValidation__uset_logoAbPath(this, AbPath__new_2(jm_getNodeValue_0(DomSearchHelper__s_getNode_2__hSU(jgetf_IMAGEPATH(LogoData__s_getInstance_0()), jm_getChildNodes_0(l_node))), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	LogoValidation__uset_logoFile(this, jm_getNodeValue_0(DomSearchHelper__s_getNode_2__hSU(jgetf_IMAGEFILENAME(LogoData__s_getInstance_0()), jm_getChildNodes_0(l_node))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogoValidation__new_1(p_node int64) int64 {
	LogoValidation__clinit()
	var this int64 = jnew(jcid_LogoValidation, jsize_LogoValidation)
	_ = this
	LogoValidation__init_1(this, p_node)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LogoValidation__init_b_1(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	Validation__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LogoValidation__initFields(this)
	LogoValidation__uset_isFile(this, 1)
	jm_getFormData_1__hO(this, l_hashMap)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LogoValidation__new_b_1(p_hashMap int64) int64 {
	LogoValidation__clinit()
	var this int64 = jnew(jcid_LogoValidation, jsize_LogoValidation)
	_ = this
	LogoValidation__init_b_1(this, p_hashMap)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LogoValidation__m_getFormData_1__pO(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	LogoValidation__uset_logoFileItem(this, jm_get_1__hS(l_hashMap, jgetf_IMAGE(LogoData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	LogoValidation__uset_logoAbPath(this, AbPath__new_2(jm_get_1__hS(l_hashMap, jgetf_IMAGEPATH(LogoData__s_getInstance_0())), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((LogoValidation__uget_logoFileItem(this) != 0))) {
		LogoValidation__uset_logoFile(this, jm_generateFileName_1__hS(HttpRequestUtil__s_getInstance_0(), jm_getName_0(LogoValidation__uget_logoFileItem(this))))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_db1fb5379553, "HashMap: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_toString_0(l_hashMap))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_93ed9596bfb3, "\x0aLogoFileName: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, LogoValidation__uget_logoFile(this))
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(LogoValidation__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_1ff4ad8ffa51, "getFormData()"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func LogoValidation__m_isValid_0(this int64) int64 {
	for {
		var l_valid int64 = 1
		_ = l_valid
		var l_fileData int64 = FileData__s_getInstance_0()
		_ = l_fileData
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(LogoValidation__uget_logUtil(this), jr_literal(&jls_228910cbceb3, "LogoValidation"), this, jgetf_IS_VALID(LogoValidation__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidRequired_3__hSII(StringValidationUtil__s_getInstance_0(), jm_toString_0(LogoValidation__uget_logoAbPath(this)), 0, 512))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(LogoValidation__uget_logUtil(this), jr_concat(jr_literal(&jls_623497d5b1c9, "logoPath is invalid: "), jm_toString_0(LogoValidation__uget_logoAbPath(this))), this, jgetf_IS_VALID(LogoValidation__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			return 0
		}
		if jt(jnot(jm_isValidRequired_3__hSII(StringValidationUtil__s_getInstance_0(), LogoValidation__uget_logoFile(this), jgetf_MINLEN(l_fileData), jgetf_MAXLEN(l_fileData)))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(LogoValidation__uget_logUtil(this), jr_concat(jr_literal(&jls_18a3fa583035, "logoFile is invalid: "), LogoValidation__uget_logoFile(this)), this, jgetf_IS_VALID(LogoValidation__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
			}
			return 0
		}
		if jt(LogoValidation__uget_isFile(this)) {
			if jt(jb((LogoValidation__uget_logoFileItem(this) == 0))) {
				return 0
			}
			if jt(jb((jt(jb((jm_getSize_0(LogoValidation__uget_logoFileItem(this)) > jgetf_MAXIMAGEFILESIZE(l_fileData)))) || jt(jb((jm_getSize_0(LogoValidation__uget_logoFileItem(this)) < jgetf_MINIMAGEFILESIZE(l_fileData))))))) {
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(LogoValidation__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_487d3af7cd39, "Image File Is Not The Right Size. "), jr_strOfLong(jgetf_MINIMAGEFILESIZE(l_fileData))), jr_literal(&jls_b9fcbe5c0e7c, "< > ")), jr_strOfLong(jgetf_MAXIMAGEFILESIZE(l_fileData))), this, jgetf_IS_VALID(LogoValidation__uget_commonStrings(this)))
					if (jexc != 0) {
						break
					}
				}
				return 0
			}
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(LogoValidation__uget_logUtil(this), jr_concat(jr_literal(&jls_3fe5a804d384, "Logo Validation: "), jr_strOf(l_valid)), this, jgetf_IS_VALID(LogoValidation__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		return l_valid
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(LogoValidation__uget_logUtil(this), jr_literal(&jls_802081ef9e75, "Failed to validate form"), this, jgetf_IS_VALID(LogoValidation__uget_commonStrings(this)), l_e)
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
func LogoValidation__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_1289e056531c, "Logo is not valid."))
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(LogoValidation__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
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
func LogoValidation__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func LogoValidation__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func LogoValidation__m_toHashMap_0(this int64) int64 {
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_IMAGE(LogoData__s_getInstance_0()), jgetf_EMPTY_STRING(l_stringUtil))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((LogoValidation__uget_logoFile(this) != 0))) {
		jm_put_2__hSS(l_hashMap, jgetf_IMAGEPATH(LogoData__s_getInstance_0()), jm_toString_0(LogoValidation__uget_logoAbPath(this)))
		if (jexc != 0) {
			return 0
		}
		jm_put_2__hSS(l_hashMap, jgetf_IMAGEFILENAME(LogoData__s_getInstance_0()), LogoValidation__uget_logoFile(this))
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_put_2__hSN(l_hashMap, jgetf_IMAGEPATH(LogoData__s_getInstance_0()), 0)
		if (jexc != 0) {
			return 0
		}
		jm_put_2__hSS(l_hashMap, jgetf_IMAGEFILENAME(LogoData__s_getInstance_0()), LogoValidation__uget_logoFile(this))
		if (jexc != 0) {
			return 0
		}
	}
	return l_hashMap
	return 0
	return 0
}
func LogoValidation__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	var l_hashMap int64 = jm_toHashMap_0(this)
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	return ModDomHelper__s_createNameValueNodes_3__hOSO(l_document, jgetf_NAME(LogoData__s_getInstance_0()), l_hashMap)
	return 0
	return 0
}
func LogoValidation__m_processLogoFile_0(this int64) int64 {
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_bcf5087e92d4, "Processing logoFile: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_toString_0(LogoValidation__uget_logoAbPath(this)))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, LogoValidation__uget_logoFile(this))
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(LogoValidation__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_9b131886368b, "processLogoFile()"))
		if (jexc != 0) {
			return 0
		}
	}
	jm_saveFiles_1__hO(LogoImageFileUtil__new_2(LogoValidation__uget_logoAbPath(this), LogoValidation__uget_logoFile(this)), LogoValidation__uget_logoFileItem(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_db1fb5379553 int64 = 0
var jls_93ed9596bfb3 int64 = 0
var jls_1ff4ad8ffa51 int64 = 0
var jls_228910cbceb3 int64 = 0
var jls_623497d5b1c9 int64 = 0
var jls_18a3fa583035 int64 = 0
var jls_487d3af7cd39 int64 = 0
var jls_b9fcbe5c0e7c int64 = 0
var jls_3fe5a804d384 int64 = 0
var jls_802081ef9e75 int64 = 0
var jls_1289e056531c int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_fe2bbede6208 int64 = 0
var jls_bcf5087e92d4 int64 = 0
var jls_9b131886368b int64 = 0

