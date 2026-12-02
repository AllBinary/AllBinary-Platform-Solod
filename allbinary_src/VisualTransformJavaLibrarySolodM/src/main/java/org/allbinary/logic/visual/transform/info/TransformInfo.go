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
// jpackage org.allbinary.logic.visual.transform.info
// jclass TransformInfo extends Object implements TransformInfoInterface
// jfield TransformInfo logUtil commonStrings abeClientInformation isChild name storeName objectFileName anyType objectConfigFileName objectConfigInterface template templateFileName dataFileName data
var TransformInfo__sinit int64 = 0
func TransformInfo__clinit() int64 {
	if (TransformInfo__sinit != 0) {
		return 0
	}
	TransformInfo__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func TransformInfo__initFields(this int64) int64 {
	TransformInfo__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	TransformInfo__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	TransformInfo__uset_abeClientInformation(this, ServiceClientInformationInterfaceFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	TransformInfo__uset_isChild(this, 0)
	if (jexc != 0) {
		return 0
	}
	TransformInfo__uset_data(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfo__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfo__initFields(this)
	return 0
	return 0
}
func TransformInfo__new_0() int64 {
	TransformInfo__clinit()
	var this int64 = jnew(jcid_TransformInfo, jsize_TransformInfo)
	_ = this
	TransformInfo__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfo__init_1(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfo__initFields(this)
	jm_setName_1__hS(this, l_name)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfo__new_1(p_name int64) int64 {
	TransformInfo__clinit()
	var this int64 = jnew(jcid_TransformInfo, jsize_TransformInfo)
	_ = this
	TransformInfo__init_1(this, p_name)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfo__init_5(this int64, p_name int64, p_objectFileName int64, p_objectConfigFileName int64, p_templateFileName int64, p_dataFileName int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_objectFileName int64 = p_objectFileName
	_ = l_objectFileName
	var l_objectConfigFileName int64 = p_objectConfigFileName
	_ = l_objectConfigFileName
	var l_templateFileName int64 = p_templateFileName
	_ = l_templateFileName
	var l_dataFileName int64 = p_dataFileName
	_ = l_dataFileName
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TransformInfo__initFields(this)
	jm_setName_1__hS(this, l_name)
	if (jexc != 0) {
		return 0
	}
	jm_setObjectFile_1__hS(this, l_objectFileName)
	if (jexc != 0) {
		return 0
	}
	jm_setObjectConfigFile_1__hS(this, l_objectConfigFileName)
	if (jexc != 0) {
		return 0
	}
	jm_setTemplateFile_1__hS(this, l_templateFileName)
	if (jexc != 0) {
		return 0
	}
	jm_setDataFile_1__hS(this, l_dataFileName)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfo__new_5(p_name int64, p_objectFileName int64, p_objectConfigFileName int64, p_templateFileName int64, p_dataFileName int64) int64 {
	TransformInfo__clinit()
	var this int64 = jnew(jcid_TransformInfo, jsize_TransformInfo)
	_ = this
	TransformInfo__init_5(this, p_name, p_objectFileName, p_objectConfigFileName, p_templateFileName, p_dataFileName)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TransformInfo__m_override_1__pO(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_transformInfoData int64 = TransformInfoData__s_getInstance_0()
	_ = l_transformInfoData
	if (jexc != 0) {
		return 0
	}
	var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
	_ = l_stringValidationUtil
	if (jexc != 0) {
		return 0
	}
	var l_aName int64 = jm_get_1__hS(l_hashMap, jgetf_NAME(l_transformInfoData))
	_ = l_aName
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, l_aName))) {
		TransformInfo__uset_name(this, l_aName)
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c5d4fee56114, "TransformInfo properties overridden for: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_getName_0(this))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_074826815a06, "\x0a properties: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_toString_0(l_hashMap))
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(TransformInfo__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_dfb830bfa61d, "override(HashMap hashMap)"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_aStoreName int64 = jm_get_1__hS(l_hashMap, jgetf_NAME(StoreFrontData__s_getInstance_0()))
	_ = l_aStoreName
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, l_aStoreName))) {
		TransformInfo__uset_storeName(this, l_aStoreName)
	}
	var l_aObjectFileName int64 = jm_get_1__hS(l_hashMap, jgetf_OBJECTFILENAME(l_transformInfoData))
	_ = l_aObjectFileName
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, l_aObjectFileName))) {
		TransformInfo__uset_objectFileName(this, l_aObjectFileName)
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, URLGLOBALS__s_getMainPath_0())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_XSLPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, TransformInfo__uget_storeName(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	var l_fileAbPath int64 = AbPath__new_2(jm_toString_0(l_stringBuffer), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	_ = l_fileAbPath
	if (jexc != 0) {
		return 0
	}
	var l_aObject int64 = jm_get_1__hS(l_hashMap, jgetf_OBJECT(l_transformInfoData))
	_ = l_aObject
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, l_aObject))) {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformInfo__uget_logUtil(this), jr_concat(jr_literal(&jls_e969b30607e2, "TransformInfo override view Object for: "), jm_getName_0(this)), this, jr_literal(&jls_dfb830bfa61d, "override(HashMap hashMap)"))
			if (jexc != 0) {
				return 0
			}
		}
		var l_fileDataString int64 = jm_get_1__hO(CryptFileReader__new_2(jgetf_UNCRYPTED_EXTENSION(TransformInfoObjectData__s_getInstance_0()), jgetf_ENCRYPTED_EXTENSION(TransformInfoObjectData__s_getInstance_0())), AbPath__new_2(jm_toString_0(l_fileAbPath), l_aObject))
		_ = l_fileDataString
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_fileDataString != 0))) {
			TransformInfo__uset_anyType(this, l_fileDataString)
		}
	}
	if jt(jnot(jm_isEmpty_1__hO(l_stringValidationUtil, jm_get_1__hS(l_hashMap, jgetf_OBJECTCONFIG(l_transformInfoData))))) {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformInfo__uget_logUtil(this), jr_concat(jr_literal(&jls_002fcb10be8a, "TransformInfo override ObjectConfig for: "), jm_getName_0(this)), this, jr_literal(&jls_dfb830bfa61d, "override(HashMap hashMap)"))
			if (jexc != 0) {
				return 0
			}
		}
		jm_setObjectConfig_1__hO(this, jm_get_1__hS(l_hashMap, jgetf_OBJECTCONFIG(l_transformInfoData)))
		if (jexc != 0) {
			return 0
		}
	}
	var l_objectConfigFileName int64 = jm_get_1__hS(l_hashMap, jgetf_OBJECTCONFIGFILENAME(l_transformInfoData))
	_ = l_objectConfigFileName
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, l_objectConfigFileName))) {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformInfo__uget_logUtil(this), jr_concat(jr_literal(&jls_878af39928cf, "TransformInfo override ObjectConfig File for: "), jm_getName_0(this)), this, jr_literal(&jls_dfb830bfa61d, "override(HashMap hashMap)"))
			if (jexc != 0) {
				return 0
			}
		}
		jm_setObjectConfigFile_1__hS(this, l_objectConfigFileName)
		if (jexc != 0) {
			return 0
		}
	}
	var l_type int64 = jm_get_1__hS(l_hashMap, jgetf_NAME(OutputTypeData__s_getInstance_0()))
	_ = l_type
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, l_type))) {
		if jt(jb((jm_getObjectConfigInterface_0(this) == 0))) {
			jm_setObjectConfigInterface_1__hO(this, TransformInfoObjectConfig__new_1(this))
			if (jexc != 0) {
				return 0
			}
		}
		jm_setOutputTypeName_1__hS(jm_getObjectConfigInterface_0(this), l_type)
		if (jexc != 0) {
			return 0
		}
	}
	var l_aTemplateFileName int64 = jm_get_1__hS(l_hashMap, jgetf_TEMPLATEFILENAME(l_transformInfoData))
	_ = l_aTemplateFileName
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, l_aTemplateFileName))) {
		TransformInfo__uset_templateFileName(this, l_aTemplateFileName)
	}
	var l_aTemplate int64 = jm_get_1__hS(l_hashMap, jgetf_TEMPLATE(l_transformInfoData))
	_ = l_aTemplate
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, l_aTemplate))) {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformInfo__uget_logUtil(this), jr_concat(jr_literal(&jls_99df59b513d1, "TransformInfo override Template for: "), jm_getName_0(this)), this, jr_literal(&jls_dfb830bfa61d, "override(HashMap hashMap)"))
			if (jexc != 0) {
				return 0
			}
		}
		var l_fileDataString int64 = jm_get_1__hO(CryptFileReader__new_2(jgetf_UNCRYPTED_EXTENSION(TransformInfoTemplateData__s_getInstance_0()), jgetf_ENCRYPTED_EXTENSION(TransformInfoTemplateData__s_getInstance_0())), AbPath__new_2(jm_toString_0(l_fileAbPath), l_aTemplate))
		_ = l_fileDataString
		if (jexc != 0) {
			return 0
		}
		if jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, l_fileDataString))) {
			TransformInfo__uset_template(this, l_fileDataString)
		}
	}
	var l_aDataFileName int64 = jm_get_1__hS(l_hashMap, jgetf_DATAFILENAME(l_transformInfoData))
	_ = l_aDataFileName
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, l_aDataFileName))) {
		TransformInfo__uset_dataFileName(this, l_aDataFileName)
	}
	var l_aData int64 = jm_get_1__hS(l_hashMap, jgetf_DATA(l_transformInfoData))
	_ = l_aData
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, l_aData))) {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformInfo__uget_logUtil(this), jr_concat(jr_literal(&jls_54f7e196c231, "TransformInfo override Data for: "), jm_getName_0(this)), this, jr_literal(&jls_dfb830bfa61d, "override(HashMap hashMap)"))
			if (jexc != 0) {
				return 0
			}
		}
		var l_fileDataString int64 = jm_get_1__hO(CryptFileReader__new_2(jgetf_UNCRYPTED_EXTENSION(TransformInfoDataData__s_getInstance_0()), jgetf_ENCRYPTED_EXTENSION(TransformInfoDataData__s_getInstance_0())), AbPath__new_2(jm_toString_0(l_fileAbPath), l_aData))
		_ = l_fileDataString
		if (jexc != 0) {
			return 0
		}
		if jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, l_fileDataString))) {
			TransformInfo__uset_data(this, l_fileDataString)
		}
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
		l_stringBuffer = StringMaker__new_0()
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_06c189f44fdc, "Name: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, l_aName)
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_e1651a1945ae, "\x0aTemp Object File: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, l_aObject)
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_83564f06608a, "\x0aTemp Object Config File: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jm_toString_0(jm_getObjectConfigFilePath_0(this)))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_72bf597eea37, "\x0aTemp Template File: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, l_aTemplate)
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f4f7a5b29408, "\x0aTemp Data File: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, l_aData)
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_e8099c7f12ea, "\x0aStore Name: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, l_aStoreName)
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_cb10ac0c783a, "\x0aObjectFile: "))
		if (jexc != 0) {
			return 0
		}
		jm_append_1(l_stringBuffer, jr_strOf(jm_getObjectFile_0(this)))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f85842800343, "->TransformInfo"))
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSOS(TransformInfo__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_4bf8c2064372, "TransformInfoInterface(HashMap)"))
		if (jexc != 0) {
			return 0
		}
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERFACTORY(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hOOS(TransformInfo__uget_logUtil(this), jm_log_0(this), this, jr_literal(&jls_40fc9be3da59, "override"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func TransformInfo__m_log_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_06c189f44fdc, "Name: "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, TransformInfo__uget_name(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_7d356c729592, "\x0aObject File: "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, TransformInfo__uget_objectFileName(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_3e0e4816be0d, "\x0aObject Config File Path: "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1(l_stringBuffer, jr_strOf(jm_getObjectConfigFile_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_a3a5791e47fe, "\x0aTemplate File: "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, TransformInfo__uget_templateFileName(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_82860463b2b8, "\x0aData File: "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, TransformInfo__uget_dataFileName(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_e8099c7f12ea, "\x0aStore Name: "))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, TransformInfo__uget_storeName(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1(l_stringBuffer, jr_strOf(jm_getObjectFile_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f85842800343, "->TransformInfo"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4bf8c2064372, "TransformInfoInterface(HashMap)"))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func TransformInfo__m_setName_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	TransformInfo__uset_name(this, l_value)
	return 0
	return 0
}
func TransformInfo__m_setStoreName_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	TransformInfo__uset_storeName(this, l_value)
	return 0
	return 0
}
func TransformInfo__m_getStoreName_0(this int64) int64 {
	return TransformInfo__uget_storeName(this)
	return 0
	return 0
}
func TransformInfo__m_setObject_1__pO(this int64, p_anyType int64) int64 {
	var l_anyType int64 = p_anyType
	_ = l_anyType
	TransformInfo__uset_anyType(this, l_anyType)
	return 0
	return 0
}
func TransformInfo__m_setObjectFile_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	TransformInfo__uset_objectFileName(this, l_value)
	return 0
	return 0
}
func TransformInfo__m_setTemplate_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	TransformInfo__uset_template(this, l_value)
	return 0
	return 0
}
func TransformInfo__m_setTemplateFile_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	TransformInfo__uset_templateFileName(this, l_value)
	return 0
	return 0
}
func TransformInfo__m_setObjectConfigFileName_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	TransformInfo__uset_objectConfigFileName(this, l_value)
	return 0
	return 0
}
func TransformInfo__m_setObjectConfigFile_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	TransformInfo__uset_objectConfigFileName(this, l_value)
	jm_setObjectConfigInterface_1__hU(this, jm_getInstance_3__hOOO(TransformInfoObjectConfigAndManipulatorFactory__s_getInstance_0(), TransformInfo__uget_abeClientInformation(this), this, jm_getObjectConfigFilePath_0(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfo__m_setObjectConfig_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	var l_document int64 = DomDocumentHelper__s_create_1__hS(l_value)
	_ = l_document
	if (jexc != 0) {
		return 0
	}
	jm_setObjectConfigInterface_1__hU(this, jm_getInstance_3__hOOO(TransformInfoObjectConfigAndManipulatorFactory__s_getInstance_0(), TransformInfo__uget_abeClientInformation(this), this, l_document))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TransformInfo__m_setDataFile_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	TransformInfo__uset_dataFileName(this, l_value)
	return 0
	return 0
}
func TransformInfo__m_setData_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	TransformInfo__uset_data(this, l_value)
	return 0
	return 0
}
func TransformInfo__m_getName_0(this int64) int64 {
	return TransformInfo__uget_name(this)
	return 0
	return 0
}
func TransformInfo__m_getObject_0(this int64) int64 {
	return TransformInfo__uget_anyType(this)
	return 0
	return 0
}
func TransformInfo__m_getObjectFile_0(this int64) int64 {
	return TransformInfo__uget_objectFileName(this)
	return 0
	return 0
}
func TransformInfo__m_getTemplate_0(this int64) int64 {
	return TransformInfo__uget_template(this)
	return 0
	return 0
}
func TransformInfo__m_getTemplateFile_0(this int64) int64 {
	return TransformInfo__uget_templateFileName(this)
	return 0
	return 0
}
func TransformInfo__m_getTemplateFilePath_0(this int64) int64 {
	return AbFilePath__new_1(jm_getTemplateFile_0(this))
	return 0
	return 0
}
func TransformInfo__m_getObjectConfigFilePath_0(this int64) int64 {
	return AbFilePath__new_1(jm_getObjectConfigFile_0(this))
	return 0
	return 0
}
func TransformInfo__m_getDataFilePath_0(this int64) int64 {
	return AbFilePath__new_1(jm_getDataFile_0(this))
	return 0
	return 0
}
func TransformInfo__m_getObjectConfigFile_0(this int64) int64 {
	return TransformInfo__uget_objectConfigFileName(this)
	return 0
	return 0
}
func TransformInfo__m_getData_0(this int64) int64 {
	var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
	_ = l_stringValidationUtil
	if (jexc != 0) {
		return 0
	}
	var l_dataFileString int64 = jm_getDataFile_0(this)
	_ = l_dataFileString
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, l_dataFileString))) {
		for {
			var l_fileData int64 = jm_get_1__hO(CryptFileReader__new_2(jgetf_UNCRYPTED_EXTENSION(TransformInfoDataData__s_getInstance_0()), jgetf_ENCRYPTED_EXTENSION(TransformInfoDataData__s_getInstance_0())), jm_getDataFilePath_0(this))
			_ = l_fileData
			if (jexc != 0) {
				break
			}
			if jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, TransformInfo__uget_data(this)))) {
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(TransformInfo__uget_logUtil(this), jr_concat(jr_literal(&jls_ef4e97b98789, "Data File overriding existing data: "), jr_strOf(jm_getDataFilePath_0(this))), this, jr_literal(&jls_a51eca2fb45f, "getData()"))
					if (jexc != 0) {
						break
					}
				}
			}
			TransformInfo__uset_data(this, l_fileData)
			break
		}
		if ((jexc != 0) && (jr_catch(jcid_Exception))) {
			var l_e int64 = jexc
			_ = l_e
			jexc = 0
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_put_4__hSOSU(TransformInfo__uget_logUtil(this), jr_concat(jr_literal(&jls_7c999b14258e, "Could Not Load Data from: "), jr_strOf(jm_getDataFile_0(this))), this, jr_literal(&jls_a51eca2fb45f, "getData()"), l_e)
				if (jexc != 0) {
					return 0
				}
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	for {
		if jt(jnot(jm_isEmpty_1__hS(l_stringValidationUtil, TransformInfo__uget_data(this)))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(TransformInfo__uget_logUtil(this), jr_concat(jr_literal(&jls_8deb4d5ffb47, "Data: "), XmlDocumentHelper__s_toString_1__hU(DomDocumentHelper__s_create_1__hS(TransformInfo__uget_data(this)))), this, jr_literal(&jls_a51eca2fb45f, "getData()"))
				if (jexc != 0) {
					break
				}
			}
		} else {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
				var l_stringBuffer int64 = StringMaker__new_0()
				_ = l_stringBuffer
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_06c189f44fdc, "Name: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, TransformInfo__uget_name(this))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_38f2471efea6, "\x0aEmpty Data For: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_dataFileString)
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jr_literal(&jls_3b2bd66a7fbc, "\x0aPath: "))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jm_toFileSystemString_0(jm_getDataFilePath_0(this)))
				if (jexc != 0) {
					break
				}
				if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
					jm_putF_3__hSOS(TransformInfo__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_a51eca2fb45f, "getData()"))
					if (jexc != 0) {
						break
					}
				}
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(TransformInfo__uget_logUtil(this), jr_concat(jr_literal(&jls_f137ea90b5a5, "Could Not Preview Data: "), TransformInfo__uget_data(this)), this, jr_literal(&jls_a51eca2fb45f, "getData()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return TransformInfo__uget_data(this)
	return 0
	return 0
}
func TransformInfo__m_getDataDocument_0(this int64) int64 {
	var l_localData int64 = jm_getData_0(this)
	_ = l_localData
	if (jexc != 0) {
		return 0
	}
	var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
	_ = l_stringValidationUtil
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isEmpty_1__hS(l_stringValidationUtil, l_localData)) {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(TransformInfo__uget_logUtil(this), jr_literal(&jls_e527aea59c18, "No Data So Creating New Document"), this, jr_literal(&jls_061ebd4de4eb, "getDataDocument()"))
			if (jexc != 0) {
				return 0
			}
		}
		return DomDocumentHelper__s_create_0()
	} else {
		var l_document int64 = DomDocumentHelper__s_create_1__hS(l_localData)
		_ = l_document
		if (jexc != 0) {
			return 0
		}
		return l_document
	}
	return 0
	return 0
}
func TransformInfo__m_getDataFile_0(this int64) int64 {
	return TransformInfo__uget_dataFileName(this)
	return 0
	return 0
}
func TransformInfo__m_toHashMap_0(this int64) int64 {
	var l_transformInfoData int64 = TransformInfoData__s_getInstance_0()
	_ = l_transformInfoData
	if (jexc != 0) {
		return 0
	}
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_NAME(l_transformInfoData), TransformInfo__uget_name(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_NAME(StoreFrontData__s_getInstance_0()), TransformInfo__uget_storeName(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_OBJECTFILENAME(l_transformInfoData), TransformInfo__uget_objectFileName(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSO(l_hashMap, jgetf_OBJECT(l_transformInfoData), TransformInfo__uget_anyType(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSO(l_hashMap, jgetf_OBJECTCONFIGFILENAME(l_transformInfoData), jm_getObjectConfigFile_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_OBJECTCONFIG(l_transformInfoData), Encoder__s_encode_1__hU(jm_getBytes_0(jm_toString_0(jm_getObjectConfigInterface_0(this)))))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_TEMPLATEFILENAME(l_transformInfoData), TransformInfo__uget_templateFileName(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_TEMPLATE(l_transformInfoData), TransformInfo__uget_template(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_DATAFILENAME(l_transformInfoData), TransformInfo__uget_dataFileName(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_DATA(l_transformInfoData), Encoder__s_encode_1__hU(jm_getBytes_0(TransformInfo__uget_data(this))))
	if (jexc != 0) {
		return 0
	}
	var l_calendar int64 = Calendar__s_getInstance_0()
	_ = l_calendar
	if (jexc != 0) {
		return 0
	}
	var l_time int64 = jr_newString1(jm_toString_0(Long__new_1(jm_getTimeInMillis_0(l_calendar))))
	_ = l_time
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_LASTMODIFIED(EntryData__s_getInstance_0()), l_time)
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func TransformInfo__m_toVector_0(this int64) int64 {
	var l_vector int64 = BasicArrayListD__new_0()
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_vector, TransformInfo__uget_name(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_vector, TransformInfo__uget_storeName(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_vector, TransformInfo__uget_objectFileName(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(l_vector, TransformInfo__uget_anyType(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(l_vector, jm_getObjectConfigFile_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_vector, Encoder__s_encode_1__hU(jm_getBytes_0(jm_toString_0(jm_getObjectConfigInterface_0(this)))))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_vector, TransformInfo__uget_templateFileName(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_vector, TransformInfo__uget_template(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_vector, TransformInfo__uget_dataFileName(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_vector, Encoder__s_encode_1__hU(jm_getBytes_0(TransformInfo__uget_data(this))))
	if (jexc != 0) {
		return 0
	}
	var l_calendar int64 = Calendar__s_getInstance_0()
	_ = l_calendar
	if (jexc != 0) {
		return 0
	}
	var l_time int64 = jr_newString1(jm_toString_0(Long__new_1(jm_getTimeInMillis_0(l_calendar))))
	_ = l_time
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_vector, l_time)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_vector, l_time)
	if (jexc != 0) {
		return 0
	}
	return l_vector
	return 0
	return 0
}
func TransformInfo__m_getKey_0(this int64) int64 {
	return jm_getName_0(this)
	return 0
	return 0
}
func TransformInfo__m_setChild_0(this int64) int64 {
	TransformInfo__uset_isChild(this, 1)
	return 0
	return 0
}
func TransformInfo__m_isChild_0(this int64) int64 {
	return TransformInfo__uget_isChild(this)
	return 0
	return 0
}
func TransformInfo__m_getObjectConfigInterface_0(this int64) int64 {
	return TransformInfo__uget_objectConfigInterface(this)
	return 0
	return 0
}
func TransformInfo__m_setObjectConfigInterface_1__pO(this int64, p_objectConfigInterface int64) int64 {
	var l_objectConfigInterface int64 = p_objectConfigInterface
	_ = l_objectConfigInterface
	TransformInfo__uset_objectConfigInterface(this, l_objectConfigInterface)
	return 0
	return 0
}
var jls_c5d4fee56114 int64 = 0
var jls_074826815a06 int64 = 0
var jls_dfb830bfa61d int64 = 0
var jls_e969b30607e2 int64 = 0
var jls_002fcb10be8a int64 = 0
var jls_878af39928cf int64 = 0
var jls_99df59b513d1 int64 = 0
var jls_54f7e196c231 int64 = 0
var jls_06c189f44fdc int64 = 0
var jls_e1651a1945ae int64 = 0
var jls_83564f06608a int64 = 0
var jls_72bf597eea37 int64 = 0
var jls_f4f7a5b29408 int64 = 0
var jls_e8099c7f12ea int64 = 0
var jls_cb10ac0c783a int64 = 0
var jls_f85842800343 int64 = 0
var jls_4bf8c2064372 int64 = 0
var jls_40fc9be3da59 int64 = 0
var jls_7d356c729592 int64 = 0
var jls_3e0e4816be0d int64 = 0
var jls_a3a5791e47fe int64 = 0
var jls_82860463b2b8 int64 = 0
var jls_ef4e97b98789 int64 = 0
var jls_a51eca2fb45f int64 = 0
var jls_7c999b14258e int64 = 0
var jls_8deb4d5ffb47 int64 = 0
var jls_38f2471efea6 int64 = 0
var jls_3b2bd66a7fbc int64 = 0
var jls_f137ea90b5a5 int64 = 0
var jls_e527aea59c18 int64 = 0
var jls_061ebd4de4eb int64 = 0

