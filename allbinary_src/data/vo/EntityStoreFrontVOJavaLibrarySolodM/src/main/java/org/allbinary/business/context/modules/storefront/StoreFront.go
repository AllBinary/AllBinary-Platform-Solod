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
// jpackage org.allbinary.business.context.modules.storefront
// jclass StoreFront extends Object implements StoreFrontInterface
// jfield StoreFront logUtil commonStrings directory stringUtil abPathUtil name basketName homeHostName homeHostNamePath hostName hostNamePath testHomeHostName testHomeHostNamePath testHostName testHostNamePath imagePath staticPath categoryPath inventoryControl contextConfigurationInterface subStores tagLocation packageLocation ftp ftpPath ftpUserName ftpPassword testFtp testFtpPath testFtpUserName testFtpPassword timeCreated lastModified MINCHAR MINSTORENAMELENGTH MAXCHAR EMPTY_STRING ONE_EMPTY_STRING_ARRAY
var StoreFront__sinit int64 = 0
var StoreFront__sv_RESOURCES int64 = 0
func StoreFront__sget_RESOURCES() int64 {
	StoreFront__clinit()
	return StoreFront__sv_RESOURCES
	return 0
}
func StoreFront__sset_RESOURCES(v int64) int64 {
	StoreFront__clinit()
	StoreFront__sv_RESOURCES = v
	return v
	return 0
}
func StoreFront__clinit() int64 {
	if (StoreFront__sinit != 0) {
		return 0
	}
	StoreFront__sinit = 1
	Object__clinit()
	StoreFront__sv_RESOURCES = jr_concat(jr_literal(&jls_cbfd4d4cc69a, " Resources"), jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
	return 0
	return 0
}
func StoreFront__initFields(this int64) int64 {
	StoreFront__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_directory(this, Directory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_stringUtil(this, StringUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_abPathUtil(this, AbPathUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_name(this, jgetf_EMPTY_STRING(StoreFront__uget_stringUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_basketName(this, jgetf_EMPTY_STRING(StoreFront__uget_stringUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_homeHostName(this, jgetf_EMPTY_STRING(StoreFront__uget_stringUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_homeHostNamePath(this, jgetf_NO_ABPATH(StoreFront__uget_abPathUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_hostName(this, jgetf_EMPTY_STRING(StoreFront__uget_stringUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_hostNamePath(this, jgetf_NO_ABPATH(StoreFront__uget_abPathUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_testHomeHostName(this, jgetf_EMPTY_STRING(StoreFront__uget_stringUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_testHomeHostNamePath(this, jgetf_NO_ABPATH(StoreFront__uget_abPathUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_testHostName(this, jgetf_EMPTY_STRING(StoreFront__uget_stringUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_testHostNamePath(this, jgetf_NO_ABPATH(StoreFront__uget_abPathUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_imagePath(this, jgetf_NO_ABPATH(StoreFront__uget_abPathUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_staticPath(this, jgetf_NO_ABPATH(StoreFront__uget_abPathUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_categoryPath(this, jgetf_NO_ABPATH(StoreFront__uget_abPathUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_inventoryControl(this, jgetf_EMPTY_STRING(StoreFront__uget_stringUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_subStores(this, jgetf_EMPTY_STRING(StoreFront__uget_stringUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_tagLocation(this, jgetf_EMPTY_STRING(StoreFront__uget_stringUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_packageLocation(this, jgetf_EMPTY_STRING(StoreFront__uget_stringUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_ftp(this, jgetf_EMPTY_STRING(StoreFront__uget_stringUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_ftpPath(this, jgetf_NO_ABPATH(StoreFront__uget_abPathUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_ftpUserName(this, jgetf_EMPTY_STRING(StoreFront__uget_stringUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_ftpPassword(this, jgetf_EMPTY_STRING(StoreFront__uget_stringUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_testFtp(this, jgetf_EMPTY_STRING(StoreFront__uget_stringUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_testFtpPath(this, jgetf_NO_ABPATH(StoreFront__uget_abPathUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_testFtpUserName(this, jgetf_EMPTY_STRING(StoreFront__uget_stringUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_testFtpPassword(this, jgetf_EMPTY_STRING(StoreFront__uget_stringUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_timeCreated(this, jgetf_EMPTY_STRING(StoreFront__uget_stringUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_lastModified(this, jgetf_EMPTY_STRING(StoreFront__uget_stringUtil(this)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_MINCHAR(this, 0)
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_MINSTORENAMELENGTH(this, 1)
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_MAXCHAR(this, 255)
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_EMPTY_STRING(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_ONE_EMPTY_STRING_ARRAY(this, jgetf_ONE_EMPTY_STRING_ARRAY(StringUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFront__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreFront__initFields(this)
	StoreFront__uset_contextConfigurationInterface(this, ContextConfiguration__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFront__new_0() int64 {
	StoreFront__clinit()
	var this int64 = jnew(jcid_StoreFront, jsize_StoreFront)
	_ = this
	StoreFront__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreFront__init_1(this int64, p_request int64) int64 {
	var l_request int64 = p_request
	_ = l_request
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreFront__initFields(this)
	jm_getFormData_1__hU(this, jm_toHashMap_0(RequestParams__new_1(l_request)))
	if (jexc != 0) {
		return 0
	}
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(StoreFront__uget_logUtil(this), jr_literal(&jls_169b730cbea7, "TWB- needs update for adding and updating context configuration - currently defaults to admin context config"), this, jr_literal(&jls_06605d8cf0bf, "StoreFront"))
		if (jexc != 0) {
			return 0
		}
	}
	jm_setContextConfigurationInterface_1__hU(this, jm_getInstance_1__hS(ContextConfigurationInterfaceFactory__s_getInstance_0(), jr_literal(&jls_13045abc02e4, "Admin")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFront__new_1(p_request int64) int64 {
	StoreFront__clinit()
	var this int64 = jnew(jcid_StoreFront, jsize_StoreFront)
	_ = this
	StoreFront__init_1(this, p_request)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreFront__init_b_1(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreFront__initFields(this)
	jm_getFormData_1__hO(this, l_hashMap)
	if (jexc != 0) {
		return 0
	}
	var l_domDocumentString int64 = jm_get_1__hS(l_hashMap, jgetf_CONFIGURATION(StoreFrontData__s_getInstance_0()))
	_ = l_domDocumentString
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_domDocumentString == 0))) {
		var l_document int64 = DomDocumentHelper__s_create_1__hS(l_domDocumentString)
		_ = l_document
		if (jexc != 0) {
			return 0
		}
		jm_setContextConfigurationInterface_1__hU(this, jm_getInstance_1__hO(ContextConfigurationInterfaceFactory__s_getInstance_0(), l_document))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func StoreFront__new_b_1(p_hashMap int64) int64 {
	StoreFront__clinit()
	var this int64 = jnew(jcid_StoreFront, jsize_StoreFront)
	_ = this
	StoreFront__init_b_1(this, p_hashMap)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreFront__m_isColumn_1__pS(this int64, p_columnName int64) int64 {
	var l_columnName int64 = p_columnName
	_ = l_columnName
	if jt(jb((jt(jb((jm_compareTo_1__hS(l_columnName, jgetf_NAME(StoreFrontData__s_getInstance_0())) == 0))) || jt(jb((jm_compareTo_1__hS(l_columnName, UserData__sget_MAINEMAIL()) == 0)))))) {
		return 1
	} else {
		return 0
	}
	return 0
	return 0
}
func StoreFront__m_createPath_2__pSO(this int64, p_key int64, p_hashMap int64) int64 {
	var l_key int64 = p_key
	_ = l_key
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	return AbPath__new_2(jm_create_3__hSSO(this, StoreFront__uget_EMPTY_STRING(this), l_key, l_hashMap), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	return 0
	return 0
}
func StoreFront__m_createPath_3__pSSO(this int64, p_append int64, p_key int64, p_hashMap int64) int64 {
	var l_append int64 = p_append
	_ = l_append
	var l_key int64 = p_key
	_ = l_key
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	return AbPath__new_2(jm_create_3__hSSO(this, l_append, l_key, l_hashMap), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	return 0
	return 0
}
func StoreFront__m_get_2__pSO(this int64, p_key int64, p_hashMap int64) int64 {
	var l_key int64 = p_key
	_ = l_key
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	return jm_create_3__hSSO(this, StoreFront__uget_EMPTY_STRING(this), l_key, l_hashMap)
	return 0
	return 0
}
func StoreFront__m_create_3__pSSO(this int64, p_append int64, p_key int64, p_hashMap int64) int64 {
	var l_append int64 = p_append
	_ = l_append
	var l_key int64 = p_key
	_ = l_key
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_path int64 = jm_get_1__hS(l_hashMap, l_key)
	_ = l_path
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), l_path)) {
		return StoreFront__uget_EMPTY_STRING(this)
	} else {
		if jt(jm_isColumn_1__hS(this, l_path)) {
			return jr_concat(jr_strOf(jm_get_1__hS(l_hashMap, l_path)), l_append)
		} else {
			return l_path
		}
	}
	return 0
	return 0
}
func StoreFront__m_getFormData_1__pO(this int64, p_storeHashMap int64) int64 {
	var l_storeHashMap int64 = p_storeHashMap
	_ = l_storeHashMap
	var l_storeFrontData int64 = StoreFrontData__s_getInstance_0()
	_ = l_storeFrontData
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_name(this, jm_get_1__hS(l_storeHashMap, jgetf_NAME(l_storeFrontData)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_basketName(this, jm_get_1__hS(l_storeHashMap, jgetf_NAME(l_storeFrontData)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_homeHostName(this, jm_get_1__hS(l_storeHashMap, jgetf_HOMEHOSTNAME(l_storeFrontData)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_homeHostNamePath(this, jm_createPath_2__hSO(this, jgetf_HOMEHOSTNAMEPATH(l_storeFrontData), l_storeHashMap))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_hostName(this, jm_get_1__hS(l_storeHashMap, jgetf_HOSTNAME(l_storeFrontData)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_hostNamePath(this, jm_createPath_2__hSO(this, jgetf_HOSTNAMEPATH(l_storeFrontData), l_storeHashMap))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_testHomeHostName(this, jm_get_1__hS(l_storeHashMap, jgetf_TESTHOMEHOSTNAME(l_storeFrontData)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_testHomeHostNamePath(this, jm_createPath_2__hSO(this, jgetf_TESTHOMEHOSTNAMEPATH(l_storeFrontData), l_storeHashMap))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_testHostName(this, jm_get_1__hS(l_storeHashMap, jgetf_TESTHOSTNAME(l_storeFrontData)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_testHostNamePath(this, jm_createPath_2__hSO(this, jgetf_TESTHOSTNAMEPATH(l_storeFrontData), l_storeHashMap))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_imagePath(this, jm_createPath_3__hSSO(this, StoreFront__sget_RESOURCES(), jgetf_IMAGEPATH(l_storeFrontData), l_storeHashMap))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_staticPath(this, jm_createPath_3__hSSO(this, jr_concat(jr_literal(&jls_3ad39da0ce30, " Products"), jgetf_SEPARATOR(AbPathData__s_getInstance_0())), jgetf_STATICPATH(l_storeFrontData), l_storeHashMap))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_categoryPath(this, jm_createPath_3__hSSO(this, StoreFront__sget_RESOURCES(), jgetf_CATEGORYPATH(l_storeFrontData), l_storeHashMap))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_inventoryControl(this, jm_get_1__hS(l_storeHashMap, jgetf_INVENTORYCONTROL(l_storeFrontData)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_subStores(this, jm_get_1__hS(l_storeHashMap, jgetf_SUBSTORES(l_storeFrontData)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_tagLocation(this, jm_get_1__hS(l_storeHashMap, jgetf_TAGLOCATION(l_storeFrontData)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_packageLocation(this, jm_get_1__hS(l_storeHashMap, jgetf_PACKAGELOCATION(l_storeFrontData)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_ftp(this, jm_get_1__hS(l_storeHashMap, jgetf_FTP(l_storeFrontData)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_ftpPath(this, jm_createPath_2__hSO(this, jgetf_FTPPATH(l_storeFrontData), l_storeHashMap))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_ftpUserName(this, jm_get_1__hS(l_storeHashMap, jgetf_FTPUSERNAME(l_storeFrontData)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_ftpPassword(this, jm_get_1__hS(l_storeHashMap, jgetf_FTPPASSWORD(l_storeFrontData)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_testFtp(this, jm_get_1__hS(l_storeHashMap, jgetf_TESTFTP(l_storeFrontData)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_testFtpPath(this, jm_createPath_2__hSO(this, jgetf_TESTFTPPATH(l_storeFrontData), l_storeHashMap))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_testFtpUserName(this, jm_get_1__hS(l_storeHashMap, jgetf_TESTFTPUSERNAME(l_storeFrontData)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_testFtpPassword(this, jm_get_1__hS(l_storeHashMap, jgetf_TESTFTPPASSWORD(l_storeFrontData)))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_timeCreated(this, jm_get_1__hS(l_storeHashMap, jgetf_TIMECREATED(EntryData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	StoreFront__uset_lastModified(this, jm_get_1__hS(l_storeHashMap, jgetf_LASTMODIFIED(EntryData__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFront__m_isNameValid_0(this int64) int64 {
	if jt(jnot(jm_isValidRequired_3__hSII(StringValidationUtil__s_getInstance_0(), StoreFront__uget_name(this), StoreFront__uget_MINSTORENAMELENGTH(this), StoreFront__uget_MAXCHAR(this)))) {
		return 0
	} else {
		var l_isEscapedCharactersContained int64 = 0
		_ = l_isEscapedCharactersContained
		var l_storeNameEscaped int64 = StringEscapeUtils__s_escapeHtml3_1__hS(StoreFront__uget_name(this))
		_ = l_storeNameEscaped
		if (jexc != 0) {
			return 0
		}
		if jt(jb((jm_compareTo_1__hS(StoreFront__uget_name(this), l_storeNameEscaped) != 0))) {
			l_isEscapedCharactersContained = 1
		}
		var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
		_ = l_stringValidationUtil
		if (jexc != 0) {
			return 0
		}
		var l_isSpacesContained int64 = 0
		_ = l_isSpacesContained
		if jt(jm_containsSpaces_1__hS(l_stringValidationUtil, StoreFront__uget_name(this))) {
			l_isSpacesContained = 1
		}
		if jt(jb((jt(l_isSpacesContained) || jt(l_isEscapedCharactersContained)))) {
			var l_hashMap int64 = SpecialCharacterUtil__s_getHashMap_0()
			_ = l_hashMap
			if (jexc != 0) {
				return 0
			}
			jm_put_2__hAA(l_hashMap, jr_aput(jr_newArray(1), 0, jgetf_SPACE(CommonSeps__s_getInstance_0())), StoreFront__uget_ONE_EMPTY_STRING_ARRAY(this))
			if (jexc != 0) {
				return 0
			}
			StoreFront__uset_name(this, jm_all_1__hS(Replace__new_1(l_hashMap), StoreFront__uget_name(this)))
			if (jexc != 0) {
				return 0
			}
		}
	}
	return 1
	return 0
	return 0
}
func StoreFront__m_isValid_0(this int64) int64 {
	var l_valid int64 = 1
	_ = l_valid
	l_valid = jm_isNameValid_0(this)
	if (jexc != 0) {
		return 0
	}
	var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
	_ = l_stringValidationUtil
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_basketName(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_homeHostName(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, jm_toString_0(StoreFront__uget_homeHostNamePath(this)), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_hostName(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, jm_toString_0(StoreFront__uget_hostNamePath(this)), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_testHomeHostName(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, jm_toString_0(StoreFront__uget_testHomeHostNamePath(this)), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_testHostName(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, jm_toString_0(StoreFront__uget_testHostNamePath(this)), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, jm_toString_0(StoreFront__uget_imagePath(this)), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, jm_toString_0(StoreFront__uget_staticPath(this)), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, jm_toString_0(StoreFront__uget_categoryPath(this)), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_inventoryControl(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_subStores(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_tagLocation(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_packageLocation(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_ftp(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, jm_toString_0(StoreFront__uget_ftpPath(this)), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_ftpUserName(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_ftpPassword(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_testFtp(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, jm_toString_0(StoreFront__uget_testFtpPath(this)), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_testFtpUserName(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_testFtpPassword(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		l_valid = 0
	}
	if jt(jb((jm_booleanValue_0(l_valid) == 1))) {
		return 1
	} else {
		return 0
	}
	return 0
	return 0
}
func StoreFront__m_nameValidationInfo_0(this int64) int64 {
	var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
	_ = l_stringValidationUtil
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_name(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_a4f832865f0e, "Name is invalid. Must be < "))
		if (jexc != 0) {
			return 0
		}
		jm_appendint_1__hI(l_stringBuffer, StoreFront__uget_MAXCHAR(this))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>"))
		if (jexc != 0) {
			return 0
		}
		return jm_toString_0(l_stringBuffer)
	}
	return StoreFront__uget_EMPTY_STRING(this)
	return 0
	return 0
}
func StoreFront__m_validationInfo_0(this int64) int64 {
	for {
		var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
		_ = l_stringValidationUtil
		if (jexc != 0) {
			break
		}
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1(l_stringBuffer, jr_strOf(jm_nameValidationInfo_0(this)))
		if (jexc != 0) {
			break
		}
		if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_basketName(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2f5c9f6a6a49, "Basket name is invalid. Must be < "))
			if (jexc != 0) {
				break
			}
			jm_appendint_1__hI(l_stringBuffer, StoreFront__uget_MAXCHAR(this))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_homeHostName(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_a8761cea5f09, "Home host name is invalid. Must be < "))
			if (jexc != 0) {
				break
			}
			jm_appendint_1__hI(l_stringBuffer, StoreFront__uget_MAXCHAR(this))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, jm_toString_0(StoreFront__uget_homeHostNamePath(this)), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_bf3c5d9d3203, "Home host name path is invalid. Must be < "))
			if (jexc != 0) {
				break
			}
			jm_appendint_1__hI(l_stringBuffer, StoreFront__uget_MAXCHAR(this))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_hostName(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_26158e077161, "Host name is invalid. Must be < "))
			if (jexc != 0) {
				break
			}
			jm_appendint_1__hI(l_stringBuffer, StoreFront__uget_MAXCHAR(this))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, jm_toString_0(StoreFront__uget_hostNamePath(this)), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f37c904e9bac, "Host name path is invalid. Must be < "))
			if (jexc != 0) {
				break
			}
			jm_appendint_1__hI(l_stringBuffer, StoreFront__uget_MAXCHAR(this))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_testHomeHostName(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_1a2dc537b0ed, "Test home host name is invalid. Must be < "), jr_strOfLong(StoreFront__uget_MAXCHAR(this))), jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, jm_toString_0(StoreFront__uget_testHomeHostNamePath(this)), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_8dc878b549cd, "Test home host name path is invalid. Must be < "), jr_strOfLong(StoreFront__uget_MAXCHAR(this))), jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_testHostName(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_71db5694e734, "Test host name is invalid. Must be < "), jr_strOfLong(StoreFront__uget_MAXCHAR(this))), jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, jm_toString_0(StoreFront__uget_testHostNamePath(this)), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_0de6750a70f9, "Test host name path is invalid. Must be < "), jr_strOfLong(StoreFront__uget_MAXCHAR(this))), jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, jm_toString_0(StoreFront__uget_imagePath(this)), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_d8ebe26f67f9, "Image path is invalid. Must be < "), jr_strOfLong(StoreFront__uget_MAXCHAR(this))), jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, jm_toString_0(StoreFront__uget_staticPath(this)), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_b8057f50e687, "Static path is invalid. Must be < "), jr_strOfLong(StoreFront__uget_MAXCHAR(this))), jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, jm_toString_0(StoreFront__uget_categoryPath(this)), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_441cefb6f011, "Category path is invalid. Must be < "), jr_strOfLong(StoreFront__uget_MAXCHAR(this))), jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_inventoryControl(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_61b00325ff62, "Inventory control is invalid. Must be < "), jr_strOfLong(StoreFront__uget_MAXCHAR(this))), jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_subStores(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_49e03535e88a, "Sub stores is invalid. Must be < "), jr_strOfLong(StoreFront__uget_MAXCHAR(this))), jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_tagLocation(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_68087027b457, "Tag location is invalid. Must be < "), jr_strOfLong(StoreFront__uget_MAXCHAR(this))), jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_packageLocation(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_ea0d115469db, "Package location is invalid. Must be < "), jr_strOfLong(StoreFront__uget_MAXCHAR(this))), jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_ftp(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_74dfaed07f74, "Ftp is invalid. Must be < "), jr_strOfLong(StoreFront__uget_MAXCHAR(this))), jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, jm_toString_0(StoreFront__uget_ftpPath(this)), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_ef19649b9f47, "Ftp path is invalid. Must be < "), jr_strOfLong(StoreFront__uget_MAXCHAR(this))), jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_ftpUserName(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_edbc4d2cbf03, "Ftp username is invalid. Must be < "), jr_strOfLong(StoreFront__uget_MAXCHAR(this))), jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_ftpPassword(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_8597e3777ef6, "Ftp password is invalid. Must be < "), jr_strOfLong(StoreFront__uget_MAXCHAR(this))), jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_testFtp(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_42d5ba03c136, "Test ftp is invalid. Must be < "), jr_strOfLong(StoreFront__uget_MAXCHAR(this))), jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, jm_toString_0(StoreFront__uget_testFtpPath(this)), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_23597185f2e0, "Test ftp Path is invalid. Must be < "), jr_strOfLong(StoreFront__uget_MAXCHAR(this))), jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_testFtpUserName(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_fc78dff7c131, "Test ftp username is invalid. Must be < "), jr_strOfLong(StoreFront__uget_MAXCHAR(this))), jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>")))
			if (jexc != 0) {
				break
			}
		}
		if jt(jnot(jm_isValidNotRequired_3__hSII(l_stringValidationUtil, StoreFront__uget_testFtpPassword(this), StoreFront__uget_MINCHAR(this), StoreFront__uget_MAXCHAR(this)))) {
			jm_append_1__hS(l_stringBuffer, jr_concat(jr_concat(jr_literal(&jls_e5d894fc66ee, "Test ftp password is invalid. Must be < "), jr_strOfLong(StoreFront__uget_MAXCHAR(this))), jr_literal(&jls_f6fd187dbc1e, " and > 0 characters.<br>")))
			if (jexc != 0) {
				break
			}
		}
		return jm_toString_0(l_stringBuffer)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(StoreFront__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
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
func StoreFront__m_getTestHtmlPath_0(this int64) int64 {
	return jladd(URLGLOBALS__s_getTestHtmlPath_0(), jm_getCurrentHostNamePath_0(this))
	return 0
	return 0
}
func StoreFront__m_getCurrentHostName_0(this int64) int64 {
	var l_location int64 = StoreFront__uget_EMPTY_STRING(this)
	_ = l_location
	if jt(URLGLOBALS__s_isTestingMode_0()) {
		l_location = jm_getTestHostName_0(this)
		if (jexc != 0) {
			return 0
		}
	} else {
		l_location = jm_getHostName_0(this)
		if (jexc != 0) {
			return 0
		}
	}
	return l_location
	return 0
	return 0
}
func StoreFront__m_getCurrentHostNamePath_0(this int64) int64 {
	var l_location int64 = StoreFront__uget_EMPTY_STRING(this)
	_ = l_location
	if jt(URLGLOBALS__s_isTestingMode_0()) {
		l_location = jm_getTestHostNamePath_0(this)
		if (jexc != 0) {
			return 0
		}
	} else {
		l_location = jm_getHostNamePath_0(this)
		if (jexc != 0) {
			return 0
		}
	}
	return l_location
	return 0
	return 0
}
func StoreFront__m_getCurrentHomeHostName_0(this int64) int64 {
	var l_location int64 = StoreFront__uget_EMPTY_STRING(this)
	_ = l_location
	if jt(URLGLOBALS__s_isTestingMode_0()) {
		l_location = jm_getTestHomeHostName_0(this)
		if (jexc != 0) {
			return 0
		}
	} else {
		l_location = jm_getHomeHostName_0(this)
		if (jexc != 0) {
			return 0
		}
	}
	return l_location
	return 0
	return 0
}
func StoreFront__m_getCurrentHomeHostNamePath_0(this int64) int64 {
	var l_location int64 = StoreFront__uget_EMPTY_STRING(this)
	_ = l_location
	if jt(URLGLOBALS__s_isTestingMode_0()) {
		l_location = jm_getTestHomeHostNamePath_0(this)
		if (jexc != 0) {
			return 0
		}
	} else {
		l_location = jm_getHomeHostNamePath_0(this)
		if (jexc != 0) {
			return 0
		}
	}
	return l_location
	return 0
	return 0
}
func StoreFront__m_getName_0(this int64) int64 {
	return StoreFront__uget_name(this)
	return 0
	return 0
}
func StoreFront__m_getBasketName_0(this int64) int64 {
	return StoreFront__uget_basketName(this)
	return 0
	return 0
}
func StoreFront__m_getHomeHostName_0(this int64) int64 {
	return StoreFront__uget_homeHostName(this)
	return 0
	return 0
}
func StoreFront__m_getHomeHostNamePath_0(this int64) int64 {
	return jm_toString_0(StoreFront__uget_homeHostNamePath(this))
	return 0
	return 0
}
func StoreFront__m_getHostName_0(this int64) int64 {
	return StoreFront__uget_hostName(this)
	return 0
	return 0
}
func StoreFront__m_getHostNamePath_0(this int64) int64 {
	return jm_toString_0(StoreFront__uget_hostNamePath(this))
	return 0
	return 0
}
func StoreFront__m_getTestHomeHostName_0(this int64) int64 {
	return StoreFront__uget_testHomeHostName(this)
	return 0
	return 0
}
func StoreFront__m_getTestHomeHostNamePath_0(this int64) int64 {
	return jm_toString_0(StoreFront__uget_testHomeHostNamePath(this))
	return 0
	return 0
}
func StoreFront__m_getTestHostName_0(this int64) int64 {
	return StoreFront__uget_testHostName(this)
	return 0
	return 0
}
func StoreFront__m_getTestHostNamePath_0(this int64) int64 {
	return jm_toString_0(StoreFront__uget_testHostNamePath(this))
	return 0
	return 0
}
func StoreFront__m_getStaticPath_0(this int64) int64 {
	return jm_toString_0(StoreFront__uget_staticPath(this))
	return 0
	return 0
}
func StoreFront__m_getCategoryPath_0(this int64) int64 {
	return jm_toString_0(StoreFront__uget_categoryPath(this))
	return 0
	return 0
}
func StoreFront__m_getInventoryControl_0(this int64) int64 {
	return StoreFront__uget_inventoryControl(this)
	return 0
	return 0
}
func StoreFront__m_getSubStores_0(this int64) int64 {
	for {
		var l_tokenizer int64 = Tokenizer__new_1(jgetf_SEMICOLON(CommonSeps__s_getInstance_0()))
		_ = l_tokenizer
		if (jexc != 0) {
			break
		}
		var l_subStoreVector int64 = jm_getTokensFromString_2__hSO(l_tokenizer, StoreFront__uget_subStores(this), BasicArrayListD__new_0())
		_ = l_subStoreVector
		if (jexc != 0) {
			break
		}
		return l_subStoreVector
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFront__m_getTagLocation_0(this int64) int64 {
	return StoreFront__uget_tagLocation(this)
	return 0
	return 0
}
func StoreFront__m_getPackageLocation_0(this int64) int64 {
	return StoreFront__uget_packageLocation(this)
	return 0
	return 0
}
func StoreFront__m_getFtp_0(this int64) int64 {
	return StoreFront__uget_ftp(this)
	return 0
	return 0
}
func StoreFront__m_getFtpUserName_0(this int64) int64 {
	return StoreFront__uget_ftpUserName(this)
	return 0
	return 0
}
func StoreFront__m_getFtpPassword_0(this int64) int64 {
	return StoreFront__uget_ftpPassword(this)
	return 0
	return 0
}
func StoreFront__m_getTestFtp_0(this int64) int64 {
	return StoreFront__uget_testFtp(this)
	return 0
	return 0
}
func StoreFront__m_getTestFtpUserName_0(this int64) int64 {
	return StoreFront__uget_testFtpUserName(this)
	return 0
	return 0
}
func StoreFront__m_getTestFtpPassword_0(this int64) int64 {
	return StoreFront__uget_testFtpPassword(this)
	return 0
	return 0
}
func StoreFront__m_getFtpPath_0(this int64) int64 {
	return jm_toString_0(StoreFront__uget_ftpPath(this))
	return 0
	return 0
}
func StoreFront__m_getTestFtpPath_0(this int64) int64 {
	return jm_toString_0(StoreFront__uget_testFtpPath(this))
	return 0
	return 0
}
func StoreFront__m_getTimeCreated_0(this int64) int64 {
	return StoreFront__uget_timeCreated(this)
	return 0
	return 0
}
func StoreFront__m_getLastModified_0(this int64) int64 {
	return StoreFront__uget_lastModified(this)
	return 0
	return 0
}
func StoreFront__m_setName_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_name(this, l_value)
	return 0
	return 0
}
func StoreFront__m_setBasketName_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_basketName(this, l_value)
	return 0
	return 0
}
func StoreFront__m_setHomeHostName_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_homeHostName(this, l_value)
	return 0
	return 0
}
func StoreFront__m_setHomeHostNamePath_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_homeHostNamePath(this, AbPath__new_2(l_value, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFront__m_setHostName_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_hostName(this, l_value)
	return 0
	return 0
}
func StoreFront__m_setHostNamePath_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_hostNamePath(this, AbPath__new_2(l_value, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFront__m_setTestHomeHostName_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_testHomeHostName(this, l_value)
	return 0
	return 0
}
func StoreFront__m_setTestHomeHostNamePath_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_testHomeHostNamePath(this, AbPath__new_2(l_value, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFront__m_setTestHostName_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_testHostName(this, l_value)
	return 0
	return 0
}
func StoreFront__m_setTestHostNamePath_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_testHostNamePath(this, AbPath__new_2(l_value, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFront__m_setImagePath_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_imagePath(this, AbPath__new_2(l_value, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFront__m_setStaticPath_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_staticPath(this, AbPath__new_2(l_value, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFront__m_setCategoryPath_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_categoryPath(this, AbPath__new_2(l_value, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFront__m_setSubStores_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_subStores(this, l_value)
	return 0
	return 0
}
func StoreFront__m_setTagLocation_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_tagLocation(this, l_value)
	return 0
	return 0
}
func StoreFront__m_setPackageLocation_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_packageLocation(this, l_value)
	return 0
	return 0
}
func StoreFront__m_setInventoryControl_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_inventoryControl(this, l_value)
	return 0
	return 0
}
func StoreFront__m_getPackageLocation_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_packageLocation(this, l_value)
	return 0
	return 0
}
func StoreFront__m_setFtp_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_ftp(this, l_value)
	return 0
	return 0
}
func StoreFront__m_setFtpUserName_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_ftpUserName(this, l_value)
	return 0
	return 0
}
func StoreFront__m_setFtpPassword_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_ftpPassword(this, l_value)
	return 0
	return 0
}
func StoreFront__m_setTestFtp_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_testFtp(this, l_value)
	return 0
	return 0
}
func StoreFront__m_setTestFtpUserName_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_testFtpUserName(this, l_value)
	return 0
	return 0
}
func StoreFront__m_setTestFtpPassword_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_testFtpPassword(this, l_value)
	return 0
	return 0
}
func StoreFront__m_setTimeCreated_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_timeCreated(this, l_value)
	return 0
	return 0
}
func StoreFront__m_setLastModified_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_lastModified(this, l_value)
	return 0
	return 0
}
func StoreFront__m_setFtpPath_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_ftpPath(this, AbPath__new_2(l_value, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFront__m_setTestFtpPath_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	StoreFront__uset_testFtpPath(this, AbPath__new_2(l_value, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFront__m_createDirectories_0(this int64) int64 {
	var l_storeAbPath int64 = AbPath__new_2(jr_concat(URLGLOBALS__s_getWebappPath_0(), jr_strOf(jm_getCurrentHomeHostNamePath_0(this))), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	_ = l_storeAbPath
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_create_1__hO(StoreFront__uget_directory(this), l_storeAbPath))) {
		return 0
	}
	if jt(jnot(jm_create_1__hO(StoreFront__uget_directory(this), AbPath__new_2(jladd(l_storeAbPath, jm_getCategoryPath_0(this)), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))))) {
		return 0
	}
	if jt(jnot(jm_create_1__hO(StoreFront__uget_directory(this), AbPath__new_2(jladd(l_storeAbPath, jm_getStaticPath_0(this)), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))))) {
		return 0
	}
	return 1
	return 0
	return 0
}
func StoreFront__m_install_2__pII(this int64, p_current int64, p_total int64) int64 {
	var l_current int64 = p_current
	_ = l_current
	var l_total int64 = p_total
	_ = l_total
	for {
		if jt(jnot(jm_createDirectories_0(this))) {
			jthrow(Exception__new_1(jr_literal(&jls_3d7f8f3c9795, "Unable to create store directories")))
			if (jexc != 0) {
				break
			}
		}
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, URLGLOBALS__s_getMainPath_0())
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jgetf_XSLPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		var l_viewPath int64 = jm_toString_0(l_stringBuffer)
		_ = l_viewPath
		if (jexc != 0) {
			break
		}
		jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, l_viewPath)
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jgetf_INSTALLPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		var l_fromDirectoryAbPath int64 = AbPath__new_2(jm_toString_0(l_stringBuffer), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
		_ = l_fromDirectoryAbPath
		if (jexc != 0) {
			break
		}
		jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, l_viewPath)
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_a68ebe62017c, "special"))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		var l_fromSpecialDirectoryAbPath int64 = AbPath__new_2(jm_toString_0(l_stringBuffer), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
		_ = l_fromSpecialDirectoryAbPath
		if (jexc != 0) {
			break
		}
		jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, l_viewPath)
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jm_getName_0(this))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		var l_toDirectoryAbPath int64 = AbPath__new_2(jm_toString_0(l_stringBuffer), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
		_ = l_toDirectoryAbPath
		if (jexc != 0) {
			break
		}
		if jt(jb((l_current == 0))) {
			if jt(jnot(jm_create_1__hO(StoreFront__uget_directory(this), l_toDirectoryAbPath))) {
				jthrow(Exception__new_1(jr_concat(jr_literal(&jls_48c9f7b257c0, "Unable to create store view directory: "), jm_toString_0(l_toDirectoryAbPath))))
				if (jexc != 0) {
					break
				}
			}
		}
		var l_viewTotal int64 = jidiv((ji((l_total * 85))), 100)
		_ = l_viewTotal
		var l_installTotal int64 = jidiv((ji((l_total * 93))), 100)
		_ = l_installTotal
		if jt(jb((l_current < l_viewTotal))) {
			var l_file int64 = AbFile__s_createAbFileFromAbPath_1__hO(l_fromSpecialDirectoryAbPath)
			_ = l_file
			if (jexc != 0) {
				break
			}
			if jt(jm_isDirectory_0(l_file)) {
				var l_halfViewTotal int64 = jidiv(l_viewTotal, 2)
				_ = l_halfViewTotal
				if jt(jb((l_current < l_halfViewTotal))) {
					jm_installViews_4__hOOII(this, l_fromSpecialDirectoryAbPath, l_toDirectoryAbPath, l_current, l_halfViewTotal)
					if (jexc != 0) {
						break
					}
				} else if jt(jb((l_current < l_viewTotal))) {
					jm_installViews_4__hOOII(this, l_fromDirectoryAbPath, l_toDirectoryAbPath, ji((l_current - l_halfViewTotal)), ji((l_viewTotal - l_halfViewTotal)))
					if (jexc != 0) {
						break
					}
				}
			} else {
				jm_installViews_4__hOOII(this, l_fromDirectoryAbPath, l_toDirectoryAbPath, l_current, l_viewTotal)
				if (jexc != 0) {
					break
				}
			}
		} else if jt(jb((l_current < l_installTotal))) {
			jm_installResources_3__hOII(this, l_fromDirectoryAbPath, ji((l_current - l_viewTotal)), ji((l_installTotal - l_viewTotal)))
			if (jexc != 0) {
				break
			}
		} else {
			jm_installMedia_3__hOII(this, l_fromDirectoryAbPath, ji((l_current - l_installTotal)), ji((l_total - l_installTotal)))
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(StoreFront__uget_logUtil(this), jgetf_EXCEPTION(StoreFront__uget_commonStrings(this)), this, jr_literal(&jls_ee3aa6cba9e3, "install()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFront__m_installViews_4__pOOII(this int64, p_fromDirectoryAbPath int64, p_toDirectoryAbPath int64, p_current int64, p_total int64) int64 {
	var l_fromDirectoryAbPath int64 = p_fromDirectoryAbPath
	_ = l_fromDirectoryAbPath
	var l_toDirectoryAbPath int64 = p_toDirectoryAbPath
	_ = l_toDirectoryAbPath
	var l_current int64 = p_current
	_ = l_current
	var l_total int64 = p_total
	_ = l_total
	jm_copyDirectoryPortion_6__hOOZZII(FileUtil__s_getInstance_0(), l_fromDirectoryAbPath, l_toDirectoryAbPath, 1, 0, l_current, l_total)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFront__m_installResources_3__pOII(this int64, p_fromDirectoryAbPath int64, p_current int64, p_total int64) int64 {
	var l_fromDirectoryAbPath int64 = p_fromDirectoryAbPath
	_ = l_fromDirectoryAbPath
	var l_current int64 = p_current
	_ = l_current
	var l_total int64 = p_total
	_ = l_total
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(l_fromDirectoryAbPath))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_3cd5cd5ad141, "Resources"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	var l_installCategoryAbPath int64 = AbPath__new_2(jm_toString_0(l_stringBuffer), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	_ = l_installCategoryAbPath
	if (jexc != 0) {
		return 0
	}
	jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, URLGLOBALS__s_getMainPath_0())
	if (jexc != 0) {
		return 0
	}
	jm_append_1(l_stringBuffer, jr_strOf(jm_getCurrentHomeHostNamePath_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1(l_stringBuffer, jr_strOf(jm_getCategoryPath_0(this)))
	if (jexc != 0) {
		return 0
	}
	var l_categoryAbPath int64 = AbPath__new_2(jm_toString_0(l_stringBuffer), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	_ = l_categoryAbPath
	if (jexc != 0) {
		return 0
	}
	jm_copyDirectoryPortion_6__hOOZZII(FileUtil__s_getInstance_0(), l_installCategoryAbPath, l_categoryAbPath, 1, 0, l_current, l_total)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFront__m_installMedia_3__pOII(this int64, p_fromDirectoryAbPath int64, p_current int64, p_total int64) int64 {
	var l_fromDirectoryAbPath int64 = p_fromDirectoryAbPath
	_ = l_fromDirectoryAbPath
	var l_current int64 = p_current
	_ = l_current
	var l_total int64 = p_total
	_ = l_total
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jm_toString_0(l_fromDirectoryAbPath))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_TEMPLATEPATH(FREEBLISKET_PATH_GLOBALS__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jr_literal(&jls_e4222e15db35, "images"))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_SEPARATOR(AbPathData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	var l_viewStoreImagesDirectoryAbPath int64 = AbPath__new_2(jm_toString_0(l_stringBuffer), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	_ = l_viewStoreImagesDirectoryAbPath
	if (jexc != 0) {
		return 0
	}
	var l_storeAbPath int64 = AbPath__new_2(jr_concat(URLGLOBALS__s_getWebappPath_0(), jr_strOf(jm_getCurrentHomeHostNamePath_0(this))), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
	_ = l_storeAbPath
	if (jexc != 0) {
		return 0
	}
	jm_copyDirectoryPortion_6__hOOZZII(FileUtil__s_getInstance_0(), l_viewStoreImagesDirectoryAbPath, l_storeAbPath, 1, 0, l_current, l_total)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFront__m_toVector_0(this int64) int64 {
	var l_dataVector int64 = BasicArrayListD__new_0()
	_ = l_dataVector
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, StoreFront__uget_name(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, StoreFront__uget_homeHostName(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, jm_toString_0(StoreFront__uget_homeHostNamePath(this)))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, StoreFront__uget_hostName(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, jm_toString_0(StoreFront__uget_hostNamePath(this)))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, StoreFront__uget_testHomeHostName(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, jm_toString_0(StoreFront__uget_testHomeHostNamePath(this)))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, StoreFront__uget_testHostName(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, jm_toString_0(StoreFront__uget_testHostNamePath(this)))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, jm_toString_0(StoreFront__uget_imagePath(this)))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, jm_toString_0(StoreFront__uget_staticPath(this)))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, jm_toString_0(StoreFront__uget_categoryPath(this)))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, StoreFront__uget_inventoryControl(this))
	if (jexc != 0) {
		return 0
	}
	var l_contextConfigurationDomDocumentMapping int64 = ContextConfigurationDomDocumentMapping__new_1(jm_getContextConfigurationInterface_0(this))
	_ = l_contextConfigurationDomDocumentMapping
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, jm_toDomDocumentString_0(l_contextConfigurationDomDocumentMapping))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, StoreFront__uget_subStores(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, StoreFront__uget_tagLocation(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, StoreFront__uget_packageLocation(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, StoreFront__uget_ftp(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, jm_toString_0(StoreFront__uget_ftpPath(this)))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, StoreFront__uget_ftpUserName(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, StoreFront__uget_ftpPassword(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, StoreFront__uget_testFtp(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, jm_toString_0(StoreFront__uget_testFtpPath(this)))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, StoreFront__uget_testFtpUserName(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, StoreFront__uget_testFtpPassword(this))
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
	jm_add_1__hS(l_dataVector, l_time)
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hS(l_dataVector, l_time)
	if (jexc != 0) {
		return 0
	}
	return l_dataVector
	return 0
	return 0
}
func StoreFront__m_toHashMap_0(this int64) int64 {
	var l_storeFrontData int64 = StoreFrontData__s_getInstance_0()
	_ = l_storeFrontData
	if (jexc != 0) {
		return 0
	}
	var l_dataHashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_dataHashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_NAME(l_storeFrontData), StoreFront__uget_name(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_HOMEHOSTNAME(l_storeFrontData), StoreFront__uget_homeHostName(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_HOMEHOSTNAMEPATH(l_storeFrontData), jm_toString_0(StoreFront__uget_homeHostNamePath(this)))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_HOSTNAME(l_storeFrontData), StoreFront__uget_hostName(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_HOSTNAMEPATH(l_storeFrontData), jm_toString_0(StoreFront__uget_hostNamePath(this)))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_TESTHOMEHOSTNAME(l_storeFrontData), StoreFront__uget_testHomeHostName(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_TESTHOMEHOSTNAMEPATH(l_storeFrontData), jm_toString_0(StoreFront__uget_testHomeHostNamePath(this)))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_TESTHOSTNAME(l_storeFrontData), StoreFront__uget_testHostName(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_TESTHOSTNAMEPATH(l_storeFrontData), jm_toString_0(StoreFront__uget_testHostNamePath(this)))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_IMAGEPATH(l_storeFrontData), jm_toString_0(StoreFront__uget_imagePath(this)))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_STATICPATH(l_storeFrontData), jm_toString_0(StoreFront__uget_staticPath(this)))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_CATEGORYPATH(l_storeFrontData), jm_toString_0(StoreFront__uget_categoryPath(this)))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_INVENTORYCONTROL(l_storeFrontData), StoreFront__uget_inventoryControl(this))
	if (jexc != 0) {
		return 0
	}
	var l_contextConfigurationDomDocumentMapping int64 = ContextConfigurationDomDocumentMapping__new_1(jm_getContextConfigurationInterface_0(this))
	_ = l_contextConfigurationDomDocumentMapping
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_CONFIGURATION(l_storeFrontData), jm_toDomDocumentString_0(l_contextConfigurationDomDocumentMapping))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_SUBSTORES(l_storeFrontData), StoreFront__uget_subStores(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_TAGLOCATION(l_storeFrontData), StoreFront__uget_tagLocation(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_PACKAGELOCATION(l_storeFrontData), StoreFront__uget_packageLocation(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_FTP(l_storeFrontData), StoreFront__uget_ftp(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_FTPPATH(l_storeFrontData), jm_toString_0(StoreFront__uget_ftpPath(this)))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_FTPUSERNAME(l_storeFrontData), StoreFront__uget_ftpUserName(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_FTPPASSWORD(l_storeFrontData), StoreFront__uget_ftpPassword(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_TESTFTP(l_storeFrontData), StoreFront__uget_testFtp(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_TESTFTPPATH(l_storeFrontData), jm_toString_0(StoreFront__uget_testFtpPath(this)))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_TESTFTPUSERNAME(l_storeFrontData), StoreFront__uget_testFtpUserName(this))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_dataHashMap, jgetf_TESTFTPPASSWORD(l_storeFrontData), StoreFront__uget_testFtpPassword(this))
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
	jm_put_2__hSS(l_dataHashMap, jgetf_LASTMODIFIED(EntryData__s_getInstance_0()), l_time)
	if (jexc != 0) {
		return 0
	}
	return l_dataHashMap
	return 0
	return 0
}
func StoreFront__m_getKey_0(this int64) int64 {
	return jm_getName_0(this)
	return 0
	return 0
}
func StoreFront__m_getContextConfigurationInterface_0(this int64) int64 {
	return StoreFront__uget_contextConfigurationInterface(this)
	return 0
	return 0
}
func StoreFront__m_setContextConfigurationInterface_1__pO(this int64, p_contextConfigurationInterface int64) int64 {
	var l_contextConfigurationInterface int64 = p_contextConfigurationInterface
	_ = l_contextConfigurationInterface
	StoreFront__uset_contextConfigurationInterface(this, l_contextConfigurationInterface)
	return 0
	return 0
}
var jls_cbfd4d4cc69a int64 = 0
var jls_169b730cbea7 int64 = 0
var jls_06605d8cf0bf int64 = 0
var jls_13045abc02e4 int64 = 0
var jls_3ad39da0ce30 int64 = 0
var jls_a4f832865f0e int64 = 0
var jls_f6fd187dbc1e int64 = 0
var jls_2f5c9f6a6a49 int64 = 0
var jls_a8761cea5f09 int64 = 0
var jls_bf3c5d9d3203 int64 = 0
var jls_26158e077161 int64 = 0
var jls_f37c904e9bac int64 = 0
var jls_1a2dc537b0ed int64 = 0
var jls_8dc878b549cd int64 = 0
var jls_71db5694e734 int64 = 0
var jls_0de6750a70f9 int64 = 0
var jls_d8ebe26f67f9 int64 = 0
var jls_b8057f50e687 int64 = 0
var jls_441cefb6f011 int64 = 0
var jls_61b00325ff62 int64 = 0
var jls_49e03535e88a int64 = 0
var jls_68087027b457 int64 = 0
var jls_ea0d115469db int64 = 0
var jls_74dfaed07f74 int64 = 0
var jls_ef19649b9f47 int64 = 0
var jls_edbc4d2cbf03 int64 = 0
var jls_8597e3777ef6 int64 = 0
var jls_42d5ba03c136 int64 = 0
var jls_23597185f2e0 int64 = 0
var jls_fc78dff7c131 int64 = 0
var jls_e5d894fc66ee int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_fe2bbede6208 int64 = 0
var jls_3d7f8f3c9795 int64 = 0
var jls_a68ebe62017c int64 = 0
var jls_48c9f7b257c0 int64 = 0
var jls_ee3aa6cba9e3 int64 = 0
var jls_3cd5cd5ad141 int64 = 0
var jls_e4222e15db35 int64 = 0

