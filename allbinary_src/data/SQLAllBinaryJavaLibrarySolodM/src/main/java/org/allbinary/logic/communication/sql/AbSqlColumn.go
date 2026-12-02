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
// jclass AbSqlColumn extends AbSqlTable
// jfield AbSqlColumn logUtil LARGEST_INT_VALUE_IN_COLUMN METHOD_GET_LARGETS_INTEGER_IN_COLUMN METHOD_GET_COLUMN METHOD_GET_COLUMN_WHERE INVALID_RESULT
var AbSqlColumn__sinit int64 = 0
func AbSqlColumn__clinit() int64 {
	if (AbSqlColumn__sinit != 0) {
		return 0
	}
	AbSqlColumn__sinit = 1
	AbSqlTable__clinit()
	return 0
	return 0
}
func AbSqlColumn__initFields(this int64) int64 {
	AbSqlColumn__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AbSqlColumn__uset_LARGEST_INT_VALUE_IN_COLUMN(this, jr_literal(&jls_61ff45128c9b, "\x0aLargest Int Value in column: "))
	if (jexc != 0) {
		return 0
	}
	AbSqlColumn__uset_METHOD_GET_LARGETS_INTEGER_IN_COLUMN(this, jr_literal(&jls_2c9ce4fa4298, "getLargestIntegerInColumn"))
	if (jexc != 0) {
		return 0
	}
	AbSqlColumn__uset_METHOD_GET_COLUMN(this, jr_literal(&jls_6c9fd97a85d2, "getColumn"))
	if (jexc != 0) {
		return 0
	}
	AbSqlColumn__uset_METHOD_GET_COLUMN_WHERE(this, jr_literal(&jls_7c90f769b9ce, "getColumnWhere"))
	if (jexc != 0) {
		return 0
	}
	AbSqlColumn__uset_INVALID_RESULT(this, jr_literal(&jls_907ea0b4ab6b, "-1"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbSqlColumn__init_1(this int64, p_databaseConnectionInfoInterface int64) int64 {
	var l_databaseConnectionInfoInterface int64 = p_databaseConnectionInfoInterface
	_ = l_databaseConnectionInfoInterface
	AbSqlTable__init_1(this, l_databaseConnectionInfoInterface)
	if (jexc != 0) {
		return 0
	}
	AbSqlColumn__initFields(this)
	return 0
	return 0
}
func AbSqlColumn__new_1(p_databaseConnectionInfoInterface int64) int64 {
	AbSqlColumn__clinit()
	var this int64 = jnew(jcid_AbSqlColumn, jsize_AbSqlColumn)
	_ = this
	AbSqlColumn__init_1(this, p_databaseConnectionInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AbSqlColumn__m_getLargestIntegerInColumnWhere_3__pSSS(this int64, p_columnName int64, p_key int64, p_value int64) int64 {
	var l_columnName int64 = p_columnName
	_ = l_columnName
	var l_key int64 = p_key
	_ = l_key
	var l_value int64 = p_value
	_ = l_value
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_SELECT(AbSqlColumn__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_columnName)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_FROM(AbSqlColumn__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hU(l_stringBuffer, jm_getTableName_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_WHERE(AbSqlColumn__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_key)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_EQUAL_QUOTE(AbSqlColumn__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_value)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_CLOSE_QUOTE(AbSqlColumn__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	var l_sqlStatement int64 = jm_toString_0(l_stringBuffer)
	_ = l_sqlStatement
	if (jexc != 0) {
		return 0
	}
	for {
		var l_largest int64 = 0
		_ = l_largest
		var l_rset int64 = AbSqlColumn__u_executeSQLStatement_1__hS(this, l_sqlStatement)
		_ = l_rset
		if (jexc != 0) {
			break
		}
		for jt(jm_next_0(l_rset)) {
			var l_intValue int64 = jm_getInt_1__hS(l_rset, l_columnName)
			_ = l_intValue
			if (jexc != 0) {
				break
			}
			if jt(jb((l_intValue > l_largest))) {
				l_largest = l_intValue
			}
		}
		if (jexc != 0) {
			break
		}
		var l_largestAsString int64 = jm_toString_0(Integer__new_1(l_largest))
		_ = l_largestAsString
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_SQL_STATEMENT_LABEL(AbSqlColumn__uget_sqlStrings(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_sqlStatement)
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, AbSqlColumn__uget_LARGEST_INT_VALUE_IN_COLUMN(this))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_largestAsString)
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(AbSqlColumn__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, AbSqlColumn__uget_METHOD_GET_LARGETS_INTEGER_IN_COLUMN(this))
			if (jexc != 0) {
				break
			}
		}
		return l_largestAsString
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AbSqlColumn__uget_logUtil(this), jr_concat(jr_strOf(AbSqlColumn__uget_FAILED_SQL_STATEMENT(this)), l_sqlStatement), this, AbSqlColumn__uget_METHOD_GET_LARGETS_INTEGER_IN_COLUMN(this), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return AbSqlColumn__uget_INVALID_RESULT(this)
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbSqlColumn__m_getColumn_1__pS(this int64, p_columnName int64) int64 {
	var l_columnName int64 = p_columnName
	_ = l_columnName
	var l_column int64 = BasicArrayListD__new_0()
	_ = l_column
	if (jexc != 0) {
		return 0
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_SELECT(AbSqlColumn__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_columnName)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_FROM(AbSqlColumn__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hU(l_stringBuffer, jm_getTableName_0(this))
	if (jexc != 0) {
		return 0
	}
	var l_sqlStatement int64 = jm_toString_0(l_stringBuffer)
	_ = l_sqlStatement
	if (jexc != 0) {
		return 0
	}
	for {
		var l_rset int64 = AbSqlColumn__u_executeSQLStatement_1__hS(this, l_sqlStatement)
		_ = l_rset
		if (jexc != 0) {
			break
		}
		for jt(jm_next_0(l_rset)) {
			var l_field int64 = jm_toString_0(jm_getObject_1__hS(l_rset, l_columnName))
			_ = l_field
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_column, l_field)
			if (jexc != 0) {
				break
			}
		}
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_SQL_STATEMENT_LABEL(AbSqlColumn__uget_sqlStrings(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_sqlStatement)
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_COLUMN_VALUE(AbSqlColumn__uget_sqlStrings(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_toString_0(l_column))
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(AbSqlColumn__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, AbSqlColumn__uget_METHOD_GET_COLUMN(this))
			if (jexc != 0) {
				break
			}
		}
		return l_column
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AbSqlColumn__uget_logUtil(this), jr_concat(jr_strOf(AbSqlColumn__uget_FAILED_SQL_STATEMENT(this)), l_sqlStatement), this, AbSqlColumn__uget_METHOD_GET_COLUMN(this), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_column
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AbSqlColumn__m_getColumnWhere_3__pSSS(this int64, p_columnName int64, p_key int64, p_value int64) int64 {
	var l_columnName int64 = p_columnName
	_ = l_columnName
	var l_key int64 = p_key
	_ = l_key
	var l_value int64 = p_value
	_ = l_value
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_SELECT(AbSqlColumn__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_columnName)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_FROM(AbSqlColumn__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hU(l_stringBuffer, jm_getTableName_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_WHERE(AbSqlColumn__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_key)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_EQUAL_QUOTE(AbSqlColumn__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, l_value)
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_CLOSE_QUOTE(AbSqlColumn__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	var l_sqlStatement int64 = jm_toString_0(l_stringBuffer)
	_ = l_sqlStatement
	if (jexc != 0) {
		return 0
	}
	var l_column int64 = BasicArrayListD__new_0()
	_ = l_column
	if (jexc != 0) {
		return 0
	}
	var l_rset int64 = 0
	_ = l_rset
	var l_field int64 = 0
	_ = l_field
	for {
		l_rset = AbSqlColumn__u_executeSQLStatement_1__hS(this, l_sqlStatement)
		if (jexc != 0) {
			break
		}
		for jt(jm_next_0(l_rset)) {
			l_field = jm_toString_0(jm_getObject_1__hS(l_rset, l_columnName))
			if (jexc != 0) {
				break
			}
			jm_add_1__hS(l_column, l_field)
			if (jexc != 0) {
				break
			}
		}
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_SQL_STATEMENT_LABEL(AbSqlColumn__uget_sqlStrings(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, l_sqlStatement)
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jgetf_COLUMN_VALUE(AbSqlColumn__uget_sqlStrings(this)))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jm_toString_0(l_column))
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(AbSqlColumn__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, AbSqlColumn__uget_METHOD_GET_COLUMN_WHERE(this))
			if (jexc != 0) {
				break
			}
		}
		return l_column
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AbSqlColumn__uget_logUtil(this), jr_concat(jr_strOf(AbSqlColumn__uget_FAILED_SQL_STATEMENT(this)), l_sqlStatement), this, AbSqlColumn__uget_METHOD_GET_COLUMN_WHERE(this), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_column
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_61ff45128c9b int64 = 0
var jls_2c9ce4fa4298 int64 = 0
var jls_6c9fd97a85d2 int64 = 0
var jls_7c90f769b9ce int64 = 0
var jls_907ea0b4ab6b int64 = 0

