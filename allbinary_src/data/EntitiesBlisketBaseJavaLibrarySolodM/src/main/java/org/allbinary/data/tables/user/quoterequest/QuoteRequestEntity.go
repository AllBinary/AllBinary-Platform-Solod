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
// jpackage org.allbinary.data.tables.user.quoterequest
// jclass QuoteRequestEntity extends AbSqlBean implements QuoteRequestEntityInterface
// jfield QuoteRequestEntity logUtil tableName
var QuoteRequestEntity__sinit int64 = 0
func QuoteRequestEntity__clinit() int64 {
	if (QuoteRequestEntity__sinit != 0) {
		return 0
	}
	QuoteRequestEntity__sinit = 1
	AbSqlBean__clinit()
	return 0
	return 0
}
func QuoteRequestEntity__initFields(this int64) int64 {
	QuoteRequestEntity__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	QuoteRequestEntity__uset_tableName(this, jr_literal(&jls_34d611e8f71c, "quoterequest"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func QuoteRequestEntity__init_0(this int64) int64 {
	AbSqlBean__init_1(this, UserDbInitInfo__new_0())
	if (jexc != 0) {
		return 0
	}
	QuoteRequestEntity__initFields(this)
	jm_setTableName_1__hS(this, QuoteRequestEntity__uget_tableName(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func QuoteRequestEntity__new_0() int64 {
	QuoteRequestEntity__clinit()
	var this int64 = jnew(jcid_QuoteRequestEntity, jsize_QuoteRequestEntity)
	_ = this
	QuoteRequestEntity__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func QuoteRequestEntity__m_insert_1__pO(this int64, p_values int64) int64 {
	var l_values int64 = p_values
	_ = l_values
	for {
		AbSqlBean__m_insert_1__hO(this, l_values)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOU(QuoteRequestEntity__uget_logUtil(this), jgetf_SUCCESS(QuoteRequestEntity__uget_commonStrings(this)), this, QuoteRequestEntity__uget_INSERT(this))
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOUU(QuoteRequestEntity__uget_logUtil(this), jgetf_FAILURE(QuoteRequestEntity__uget_commonStrings(this)), this, QuoteRequestEntity__uget_INSERT(this), l_e)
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
func QuoteRequestEntity__m_get_2__pSI(this int64, p_userName int64, p_id int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	var l_id int64 = p_id
	_ = l_id
	var l_row int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_row
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_row, UserData__sget_USERNAME(), l_userName)
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_row, jgetf_ID(QuoteRequestData__s_getInstance_0()), jr_strOfLong(l_id))
	if (jexc != 0) {
		return 0
	}
	var l_quoteRequestHashMap int64 = AbSqlBean__m_getRow_1__hO(this, l_row)
	_ = l_quoteRequestHashMap
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_quoteRequestHashMap != 0))) {
		return QuoteRequest__new_1(l_quoteRequestHashMap)
	} else {
		return 0
	}
	return 0
	return 0
}
func QuoteRequestEntity__m_getIds_1__pS(this int64, p_userName int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	return AbSqlBean__m_getColumnWhere_3__hSSS(this, jgetf_ID(QuoteRequestData__s_getInstance_0()), UserData__sget_USERNAME(), l_userName)
	return 0
	return 0
}
func QuoteRequestEntity__m_deleteWhere_2__pSS(this int64, p_key int64, p_value int64) int64 {
	var l_key int64 = p_key
	_ = l_key
	var l_value int64 = p_value
	_ = l_value
	for {
		AbSqlBean__m_deleteWhere_2__hSS(this, l_key, l_value)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(QuoteRequestEntity__uget_logUtil(this), jgetf_SUCCESS(QuoteRequestEntity__uget_commonStrings(this)), this, jr_literal(&jls_11d64ad47c2c, "deleteWhere"))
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(QuoteRequestEntity__uget_logUtil(this), jgetf_FAILURE(QuoteRequestEntity__uget_commonStrings(this)), this, jr_literal(&jls_11d64ad47c2c, "deleteWhere"), l_e)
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
func QuoteRequestEntity__m_createTableStatement_0(this int64) int64 {
	var l_quoteRequestData int64 = QuoteRequestData__s_getInstance_0()
	_ = l_quoteRequestData
	if (jexc != 0) {
		return 0
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(l_stringBuffer, jgetf_CREATE_TABLE(QuoteRequestEntity__uget_sqlStrings(this))), QuoteRequestEntity__uget_tableName(this)), jgetf_START(QuoteRequestEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(jm_append_1__hS(l_stringBuffer, jgetf_ID(l_quoteRequestData)), jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(QuoteRequestEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, UserData__sget_USERNAME())
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_CHAR_COLUMN_NOT_NULL(QuoteRequestEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_PROJECT_INFO(l_quoteRequestData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_BLOB_NOT_NULL(QuoteRequestEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_CUSTOMER_COMMENTS(l_quoteRequestData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_BLOB_NOT_NULL(QuoteRequestEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_BUDGET(l_quoteRequestData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_BLOB_NOT_NULL(QuoteRequestEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_TIMEFRAME(l_quoteRequestData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_BLOB_NOT_NULL(QuoteRequestEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_COMMENTS(l_quoteRequestData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_BLOB_NOT_NULL(QuoteRequestEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_TIMECREATED(EntryData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(QuoteRequestEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_LASTMODIFIED(EntryData__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(QuoteRequestEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_PRIMARY_KEY(QuoteRequestEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_ID(l_quoteRequestData))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_END(QuoteRequestEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func QuoteRequestEntity__m_createTable_0(this int64) int64 {
	return AbSqlBean__m_createTable_1__hO(this, jm_createTableStatement_0(this))
	return 0
	return 0
}
func QuoteRequestEntity__m_dropTable_0(this int64) int64 {
	var l_result int64 = jr_newString1(AbSqlBean__m_dropTable_0(this))
	_ = l_result
	if (jexc != 0) {
		return 0
	}
	return l_result
	return 0
	return 0
}
func QuoteRequestEntity__m_update_2__pSO(this int64, p_userName int64, p_updatedValues int64) int64 {
	var l_userName int64 = p_userName
	_ = l_userName
	var l_updatedValues int64 = p_updatedValues
	_ = l_updatedValues
	AbSqlBean__m_updateWhere_3__hSSO(this, UserData__sget_USERNAME(), l_userName, l_updatedValues)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_34d611e8f71c int64 = 0
var jls_11d64ad47c2c int64 = 0

