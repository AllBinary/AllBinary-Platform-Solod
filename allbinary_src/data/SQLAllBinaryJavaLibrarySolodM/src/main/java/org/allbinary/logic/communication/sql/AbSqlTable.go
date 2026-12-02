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
// jpackage org.allbinary.logic.communication.sql
// jclass AbSqlTable extends AbSqlBasic
// jfield AbSqlTable logUtil tableName METHOD_CREATED_TABLE METHOD_DROP_TABLE TABLE_CREATION_SUCCESS DROPPED_SUCCESS
var AbSqlTable__sinit int64 = 0
func AbSqlTable__clinit() int64 {
	if (AbSqlTable__sinit != 0) {
		return 0
	}
	AbSqlTable__sinit = 1
	AbSqlBasic__clinit()
	return 0
	return 0
}
func AbSqlTable__initFields(this int64) int64 {
	AbSqlTable__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AbSqlTable__uset_METHOD_CREATED_TABLE(this, jr_literal(&jls_7e73c1824666, "createTable()"))
	if (jexc != 0) {
		return 0
	}
	AbSqlTable__uset_METHOD_DROP_TABLE(this, jr_literal(&jls_c8f0b1bfc980, "dropTable()"))
	if (jexc != 0) {
		return 0
	}
	AbSqlTable__uset_TABLE_CREATION_SUCCESS(this, jr_literal(&jls_eb4efafa916a, "Table Creation Successful: "))
	if (jexc != 0) {
		return 0
	}
	AbSqlTable__uset_DROPPED_SUCCESS(this, jr_literal(&jls_897d2775abda, " Dropped Successfully"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbSqlTable__init_1(this int64, p_databaseConnectionInfoInterface int64) int64 {
	var l_databaseConnectionInfoInterface int64 = p_databaseConnectionInfoInterface
	_ = l_databaseConnectionInfoInterface
	AbSqlBasic__init_1(this, l_databaseConnectionInfoInterface)
	if (jexc != 0) {
		return 0
	}
	AbSqlTable__initFields(this)
	return 0
	return 0
}
func AbSqlTable__new_1(p_databaseConnectionInfoInterface int64) int64 {
	AbSqlTable__clinit()
	var this int64 = jnew(jcid_AbSqlTable, jsize_AbSqlTable)
	_ = this
	AbSqlTable__init_1(this, p_databaseConnectionInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AbSqlTable__m_setTableName_1__pS(this int64, p_tableName int64) int64 {
	var l_tableName int64 = p_tableName
	_ = l_tableName
	AbSqlTable__uset_tableName(this, l_tableName)
	return 0
	return 0
}
func AbSqlTable__m_getTableName_0(this int64) int64 {
	return AbSqlTable__uget_tableName(this)
	return 0
	return 0
}
func AbSqlTable__m_createTable_1__pS(this int64, p_data int64) int64 {
	var l_data int64 = p_data
	_ = l_data
	for {
		jm_executeSQLStatement_1__hS(this, l_data)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AbSqlTable__uget_logUtil(this), jr_concat(jr_concat(jr_concat(AbSqlTable__uget_TABLE_CREATION_SUCCESS(this), AbSqlTable__uget_tableName(this)), jr_literal(&jls_552007621835, " with statement: ")), l_data), this, AbSqlTable__uget_METHOD_CREATED_TABLE(this))
			if (jexc != 0) {
				break
			}
		}
		return jr_concat(AbSqlTable__uget_tableName(this), jgetf_CREATE_RETURN(AbSqlTable__uget_sqlStrings(this)))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AbSqlTable__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_b49b3381a8bb, "Table Creation Failed: "), AbSqlTable__uget_tableName(this)), jr_literal(&jls_552007621835, " with statement: ")), l_data), this, AbSqlTable__uget_METHOD_CREATED_TABLE(this), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_concat(jr_concat(jr_literal(&jls_8c07d0efe867, "Failed to Create "), AbSqlTable__uget_tableName(this)), jr_literal(&jls_1edc77ba77aa, " table."))
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbSqlTable__m_dropTable_0(this int64) int64 {
	var l_sqlStatement int64 = jr_concat(jgetf_DROP_TABLE(AbSqlTable__uget_sqlStrings(this)), AbSqlTable__uget_tableName(this))
	_ = l_sqlStatement
	for {
		jm_executeSQLStatement_1__hS(this, l_sqlStatement)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AbSqlTable__uget_logUtil(this), jr_concat(jr_strOf(AbSqlTable__uget_SUCCESS_SQL_STATEMENT(this)), l_sqlStatement), this, AbSqlTable__uget_METHOD_DROP_TABLE(this))
			if (jexc != 0) {
				break
			}
		}
		return jr_concat(AbSqlTable__uget_tableName(this), AbSqlTable__uget_DROPPED_SUCCESS(this))
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AbSqlTable__uget_logUtil(this), jr_concat(jr_strOf(AbSqlTable__uget_FAILED_SQL_STATEMENT(this)), l_sqlStatement), this, AbSqlTable__uget_METHOD_DROP_TABLE(this), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_concat(jr_concat(jr_literal(&jls_df76b75420cd, "Failed to Drop "), AbSqlTable__uget_tableName(this)), jr_literal(&jls_1edc77ba77aa, " table."))
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_7e73c1824666 int64 = 0
var jls_c8f0b1bfc980 int64 = 0
var jls_eb4efafa916a int64 = 0
var jls_897d2775abda int64 = 0
var jls_552007621835 int64 = 0
var jls_b49b3381a8bb int64 = 0
var jls_8c07d0efe867 int64 = 0
var jls_1edc77ba77aa int64 = 0
var jls_df76b75420cd int64 = 0

