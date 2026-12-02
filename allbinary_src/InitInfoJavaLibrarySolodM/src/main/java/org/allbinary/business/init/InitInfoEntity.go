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
// jpackage org.allbinary.business.init
// jclass InitInfoEntity extends InitSql
// jfield InitInfoEntity NAME NOTHING tableName tableData NOT_IN_DB METHOD_GET METHOD_IS METHOD_ADD CREATED_SUCCESS FAILED_TO_CREATE
var InitInfoEntity__sinit int64 = 0
func InitInfoEntity__clinit() int64 {
	if (InitInfoEntity__sinit != 0) {
		return 0
	}
	InitInfoEntity__sinit = 1
	InitSql__clinit()
	return 0
	return 0
}
func InitInfoEntity__initFields(this int64) int64 {
	InitInfoEntity__uset_NAME(this, jr_literal(&jls_f920867d62e3, "InitInfoEntity"))
	if (jexc != 0) {
		return 0
	}
	InitInfoEntity__uset_NOTHING(this, jr_literal(&jls_41598857ae14, "NOTHING"))
	if (jexc != 0) {
		return 0
	}
	InitInfoEntity__uset_tableName(this, jr_literal(&jls_a318b125d257, "initdata"))
	if (jexc != 0) {
		return 0
	}
	InitInfoEntity__uset_NOT_IN_DB(this, jr_literal(&jls_9a638efe056e, "Not In DB"))
	if (jexc != 0) {
		return 0
	}
	InitInfoEntity__uset_METHOD_GET(this, jr_literal(&jls_bf4510ae7a07, "get()"))
	if (jexc != 0) {
		return 0
	}
	InitInfoEntity__uset_METHOD_IS(this, jr_literal(&jls_064b93038ed1, "is()"))
	if (jexc != 0) {
		return 0
	}
	InitInfoEntity__uset_METHOD_ADD(this, jr_literal(&jls_81b54e953c40, "add()"))
	if (jexc != 0) {
		return 0
	}
	InitInfoEntity__uset_CREATED_SUCCESS(this, jr_literal(&jls_dd36f1627cb7, " Created Successfully"))
	if (jexc != 0) {
		return 0
	}
	InitInfoEntity__uset_FAILED_TO_CREATE(this, jr_literal(&jls_8e4bb273fb59, "Failed to create "))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitInfoEntity__init_0(this int64) int64 {
	InitSql__init_1(this, UserDbInitInfo__new_0())
	if (jexc != 0) {
		return 0
	}
	InitInfoEntity__initFields(this)
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_CREATE_TABLE(InitInfoEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, InitInfoEntity__uget_tableName(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_START(InitInfoEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, InitInfoEntity__uget_NOTHING(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(InitInfoEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_TESTING(InitInfo__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(InitInfoEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_TESTHTMLPATH(InitInfo__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(InitInfoEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAINPATH(InitInfo__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(InitInfoEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_PRIMARY_KEY(InitInfoEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, InitInfoEntity__uget_NOTHING(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_END(InitInfoEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	InitInfoEntity__uset_tableData(this, jm_toString_0(l_stringBuffer))
	if (jexc != 0) {
		return 0
	}
	jm_setTable_1__hS(this, InitInfoEntity__uget_tableName(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitInfoEntity__new_0() int64 {
	InitInfoEntity__clinit()
	var this int64 = jnew(jcid_InitInfoEntity, jsize_InitInfoEntity)
	_ = this
	InitInfoEntity__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InitInfoEntity__m_get_0(this int64) int64 {
	for {
		var l_keyAndValue int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_keyAndValue
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_keyAndValue, InitInfoEntity__uget_NOTHING(this), InitInfoEntity__uget_NOTHING(this))
		if (jexc != 0) {
			break
		}
		var l_hashMap int64 = InitInfoEntity__u_getRow_1__hO(this, l_keyAndValue)
		_ = l_hashMap
		if (jexc != 0) {
			break
		}
		if jt(jb((l_hashMap != 0))) {
			jm_set_1__hO(InitInfo__s_getInstance_0(), l_hashMap)
			if (jexc != 0) {
				break
			}
			return 1
		} else {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADER(LogConfigTypeFactory__s_getInstance_0()))) {
				PreLogUtil__s_put_3__hSSS(InitInfoEntity__uget_NOT_IN_DB(this), InitInfoEntity__uget_NAME(this), InitInfoEntity__uget_METHOD_GET(this))
				if (jexc != 0) {
					break
				}
			}
			return 0
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_putOE_4__hSSSU(jgetf_EXCEPTION(InitInfoEntity__uget_commonStrings(this)), InitInfoEntity__uget_NAME(this), InitInfoEntity__uget_METHOD_GET(this), l_e)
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
func InitInfoEntity__m_is_0(this int64) int64 {
	for {
		var l_keyAndValue int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_keyAndValue
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_keyAndValue, InitInfoEntity__uget_NOTHING(this), InitInfoEntity__uget_NOTHING(this))
		if (jexc != 0) {
			break
		}
		var l_hashMap int64 = InitInfoEntity__u_getRow_1__hO(this, l_keyAndValue)
		_ = l_hashMap
		if (jexc != 0) {
			break
		}
		if jt(jb((l_hashMap != 0))) {
			return 1
		} else {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADER(LogConfigTypeFactory__s_getInstance_0()))) {
				PreLogUtil__s_put_3__hSSS(InitInfoEntity__uget_NOT_IN_DB(this), InitInfoEntity__uget_NAME(this), InitInfoEntity__uget_METHOD_IS(this))
				if (jexc != 0) {
					break
				}
			}
			return 0
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_putOE_4__hSSSU(jgetf_EXCEPTION(InitInfoEntity__uget_commonStrings(this)), InitInfoEntity__uget_NAME(this), InitInfoEntity__uget_METHOD_IS(this), l_e)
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
func InitInfoEntity__m_update_0(this int64) int64 {
	InitInfoEntity__u_updateWhere_3__hSSU(this, InitInfoEntity__uget_NOTHING(this), InitInfoEntity__uget_NOTHING(this), jm_toHashMap_0(InitInfo__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitInfoEntity__m_add_0(this int64) int64 {
	for {
		var l_values int64 = BasicArrayListD__new_0()
		_ = l_values
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_values, InitInfoEntity__uget_NOTHING(this))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_values, jm_getTesting_0(InitInfo__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_values, jm_getTestHtmlPath_0(InitInfo__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		jm_add_1__hS(l_values, jm_getMainPath_0(InitInfo__s_getInstance_0()))
		if (jexc != 0) {
			break
		}
		InitInfoEntity__u_insert_1__hO(this, l_values)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRELOADERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_putOE_4__hSSSU(jgetf_EXCEPTION(InitInfoEntity__uget_commonStrings(this)), InitInfoEntity__uget_NAME(this), InitInfoEntity__uget_METHOD_ADD(this), l_e)
			if (jexc != 0) {
				return 0
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitInfoEntity__m_createTable_0(this int64) int64 {
	if jt(InitSql__m_createTable_1__hS(this, InitInfoEntity__uget_tableData(this))) {
		return jr_concat(InitInfoEntity__uget_tableName(this), InitInfoEntity__uget_CREATED_SUCCESS(this))
	} else {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, InitInfoEntity__uget_FAILED_TO_CREATE(this))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, InitInfoEntity__uget_tableData(this))
		if (jexc != 0) {
			return 0
		}
		jm_append_1__hS(l_stringBuffer, jgetf_EXTENSION_SEP(AbPathData__s_getInstance_0()))
		if (jexc != 0) {
			return 0
		}
		return jm_toString_0(l_stringBuffer)
	}
	return 0
	return 0
}
var jls_f920867d62e3 int64 = 0
var jls_41598857ae14 int64 = 0
var jls_a318b125d257 int64 = 0
var jls_9a638efe056e int64 = 0
var jls_bf4510ae7a07 int64 = 0
var jls_064b93038ed1 int64 = 0
var jls_81b54e953c40 int64 = 0
var jls_dd36f1627cb7 int64 = 0
var jls_8e4bb273fb59 int64 = 0

