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
// jclass InitSql extends Object
// jfield InitSql stringUtil commonSeps sqlTypeStrings sqlStrings stdUtil INSERT UPDATE databaseConnectionInfoInterface userid password tableName conn useridAndPassword SUCCESS_SQL_STATEMENT FAILED_SQL_STATEMENT INIT_SQL commonStrings EQUAL_QUOTE METHOD_GET_ROW METHOD_UPDATE_WHERE ROW_VALUE_LABEL NO_RESULTS_IN_RESULT_SET INSERT_END
var InitSql__sinit int64 = 0
func InitSql__clinit() int64 {
	if (InitSql__sinit != 0) {
		return 0
	}
	InitSql__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func InitSql__initFields(this int64) int64 {
	InitSql__uset_stringUtil(this, StringUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InitSql__uset_commonSeps(this, CommonSeps__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InitSql__uset_sqlTypeStrings(this, SqlTypeStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InitSql__uset_sqlStrings(this, SqlStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InitSql__uset_stdUtil(this, StdUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InitSql__uset_INSERT(this, jr_literal(&jls_67d0156b6733, "insert"))
	if (jexc != 0) {
		return 0
	}
	InitSql__uset_UPDATE(this, jr_literal(&jls_d6b2337271d4, "update"))
	if (jexc != 0) {
		return 0
	}
	InitSql__uset_SUCCESS_SQL_STATEMENT(this, jr_literal(&jls_4b87f96d3a1d, "Success\x0aSQL Statement: "))
	if (jexc != 0) {
		return 0
	}
	InitSql__uset_FAILED_SQL_STATEMENT(this, jr_literal(&jls_6b5ded300a0c, "Failed\x0aSQL Statement: "))
	if (jexc != 0) {
		return 0
	}
	InitSql__uset_INIT_SQL(this, jr_literal(&jls_2cb9e6463b36, "InitSql"))
	if (jexc != 0) {
		return 0
	}
	InitSql__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InitSql__uset_EQUAL_QUOTE(this, jr_literal(&jls_d923f13ec2bc, "=\""))
	if (jexc != 0) {
		return 0
	}
	InitSql__uset_METHOD_GET_ROW(this, jr_literal(&jls_2bc84411d553, "getRow()"))
	if (jexc != 0) {
		return 0
	}
	InitSql__uset_METHOD_UPDATE_WHERE(this, jr_literal(&jls_2ee7aeb47fb1, "updateWhere()"))
	if (jexc != 0) {
		return 0
	}
	InitSql__uset_ROW_VALUE_LABEL(this, jr_literal(&jls_1f71feda6ecf, "Row Value: "))
	if (jexc != 0) {
		return 0
	}
	InitSql__uset_NO_RESULTS_IN_RESULT_SET(this, jr_literal(&jls_7583c1dce39c, "No Results in ResultSet"))
	if (jexc != 0) {
		return 0
	}
	InitSql__uset_INSERT_END(this, jr_literal(&jls_7057978b46a8, "')"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitSql__init_1(this int64, p_databaseConnectionInfoInterface int64) int64 {
	var l_databaseConnectionInfoInterface int64 = p_databaseConnectionInfoInterface
	_ = l_databaseConnectionInfoInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InitSql__initFields(this)
	jm_setDatabaseConnectionInfoInterface_1__hO(this, l_databaseConnectionInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InitSql__new_1(p_databaseConnectionInfoInterface int64) int64 {
	InitSql__clinit()
	var this int64 = jnew(jcid_InitSql, jsize_InitSql)
	_ = this
	InitSql__init_1(this, p_databaseConnectionInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InitSql__m_setTable_1__pS(this int64, p_tableName int64) int64 {
	var l_tableName int64 = p_tableName
	_ = l_tableName
	InitSql__uset_tableName(this, l_tableName)
	return 0
	return 0
}
func InitSql__m_setDatabaseConnectionInfoInterface_1__pO(this int64, p_databaseConnectionInfoInterface int64) int64 {
	var l_databaseConnectionInfoInterface int64 = p_databaseConnectionInfoInterface
	_ = l_databaseConnectionInfoInterface
	InitSql__uset_databaseConnectionInfoInterface(this, l_databaseConnectionInfoInterface)
	return 0
	return 0
}
func InitSql__m_createTable_1__pS(this int64, p_tableData int64) int64 {
	var l_tableData int64 = p_tableData
	_ = l_tableData
	for {
		var l_stringBuffer int64 = StringMaker__new_0()
		_ = l_stringBuffer
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d9653bd56f49, "Creating Table: "))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, l_tableData)
		if (jexc != 0) {
			break
		}
		PreLogUtil__s_put_3__hSSS(jm_toString_0(l_stringBuffer), InitSql__uget_INIT_SQL(this), jr_literal(&jls_7e73c1824666, "createTable()"))
		if (jexc != 0) {
			break
		}
		jm_executeSQLStatement_1__hS(this, l_tableData)
		if (jexc != 0) {
			break
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_putOE_4__hSSSU(jgetf_EXCEPTION(InitSql__uget_commonStrings(this)), InitSql__uget_INIT_SQL(this), jr_literal(&jls_7e73c1824666, "createTable()"), l_e)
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
func InitSql__m_dropTable_0(this int64) int64 {
	var l_sqlStatement int64 = jr_concat(jgetf_DROP_TABLE(InitSql__uget_sqlStrings(this)), InitSql__uget_tableName(this))
	_ = l_sqlStatement
	for {
		jm_executeSQLStatement_1__hS(this, l_sqlStatement)
		if (jexc != 0) {
			break
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_putOE_4__hSSSU(jgetf_EXCEPTION(InitSql__uget_commonStrings(this)), InitSql__uget_INIT_SQL(this), jr_literal(&jls_c078f7b1efe6, "dropTables()"), l_e)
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
func InitSql__m_getRow_1__pO(this int64, p_keysAndValues int64) int64 {
	var l_keysAndValues int64 = p_keysAndValues
	_ = l_keysAndValues
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_SELECT_ALL_FROM(InitSql__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, InitSql__uget_tableName(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_WHERE(InitSql__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	for {
		var l_result int64 = 0
		_ = l_result
		var l_set int64 = jm_keySet_0(l_keysAndValues)
		_ = l_set
		if (jexc != 0) {
			break
		}
		var l_keyArray int64 = jm_toArray_0(l_set)
		_ = l_keyArray
		if (jexc != 0) {
			break
		}
		var l_size int64 = jr_alen(l_keyArray)
		_ = l_size
		{
			var l_i int64 = 0
			_ = l_i
			var jfirst_N76551 bool = true
			_ = jfirst_N76551
			for {
				if (!jfirst_N76551) {
					l_i = ji((l_i + 1))
				}
				jfirst_N76551 = false
				if (!jt(jb((l_i < l_size)))) {
					break
				}
				var l_key int64 = jr_aget(l_keyArray, l_i)
				_ = l_key
				if (jexc != 0) {
					break
				}
				var l_value int64 = jr_newString1(jm_get_1__hS(l_keysAndValues, l_key))
				_ = l_value
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_key)
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jgetf_EQUAL_QUOTE(InitSql__uget_sqlStrings(this)))
				if (jexc != 0) {
					break
				}
				jm_append_1(l_stringBuffer, jr_strOf(jm_getValue_1__hS(this, l_value)))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jgetf_CLOSE_QUOTE(InitSql__uget_sqlStrings(this)))
				if (jexc != 0) {
					break
				}
				if jt(jb((l_i < ji((l_size - 1))))) {
					jm_append_1__hS(l_stringBuffer, jgetf_AND(InitSql__uget_sqlStrings(this)))
					if (jexc != 0) {
						break
					}
				}
			}
		}
		if (jexc != 0) {
			break
		}
		var l_sqlStatement int64 = jm_toString_0(l_stringBuffer)
		_ = l_sqlStatement
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_put_3__hSSS(jr_concat(jgetf_SQL_STATEMENT_LABEL(InitSql__uget_sqlStrings(this)), l_sqlStatement), InitSql__uget_INIT_SQL(this), InitSql__uget_METHOD_GET_ROW(this))
			if (jexc != 0) {
				break
			}
		}
		var l_rset int64 = jm_executeSQLStatement_1__hS(this, l_sqlStatement)
		_ = l_rset
		if (jexc != 0) {
			break
		}
		var l_resultSetMetaData int64 = jm_getMetaData_0(l_rset)
		_ = l_resultSetMetaData
		if (jexc != 0) {
			break
		}
		for jt(jm_next_0(l_rset)) {
			l_result = jm_createHashMap_0(InitSql__uget_stdUtil(this))
			if (jexc != 0) {
				break
			}
			var l_columnCount int64 = jm_getColumnCount_0(l_resultSetMetaData)
			_ = l_columnCount
			if (jexc != 0) {
				break
			}
			{
				var l_index int64 = 1
				_ = l_index
				var jfirst_N77366 bool = true
				_ = jfirst_N77366
				for {
					if (!jfirst_N77366) {
						l_index = ji((l_index + 1))
					}
					jfirst_N77366 = false
					if (!jt(jb((l_index <= l_columnCount)))) {
						break
					}
					var l_columnName int64 = jm_getColumnName_1__hI(l_resultSetMetaData, l_index)
					_ = l_columnName
					if (jexc != 0) {
						break
					}
					var l_field int64 = jm_getString_1__hS(l_rset, l_columnName)
					_ = l_field
					if (jexc != 0) {
						break
					}
					jm_put_2__hSS(l_result, l_columnName, l_field)
					if (jexc != 0) {
						break
					}
				}
			}
			if (jexc != 0) {
				break
			}
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
				PreLogUtil__s_put_3__hSSS(jr_concat(InitSql__uget_ROW_VALUE_LABEL(this), jm_toString_0(l_result)), InitSql__uget_INIT_SQL(this), InitSql__uget_METHOD_GET_ROW(this))
				if (jexc != 0) {
					break
				}
			}
			return l_result
		}
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_put_3__hSSS(InitSql__uget_NO_RESULTS_IN_RESULT_SET(this), InitSql__uget_INIT_SQL(this), InitSql__uget_METHOD_GET_ROW(this))
			if (jexc != 0) {
				break
			}
		}
		return 0
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_putOE_4__hSSSU(jr_concat(InitSql__uget_FAILED_SQL_STATEMENT(this), jr_strOf(l_stringBuffer)), InitSql__uget_INIT_SQL(this), InitSql__uget_METHOD_GET_ROW(this), l_e)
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
func InitSql__m_updateWhere_3__pSSO(this int64, p_key int64, p_value int64, p_updatedKeyValuePairs int64) int64 {
	var l_key int64 = p_key
	_ = l_key
	var l_value int64 = p_value
	_ = l_value
	var l_updatedKeyValuePairs int64 = p_updatedKeyValuePairs
	_ = l_updatedKeyValuePairs
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_UPDATE(InitSql__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, InitSql__uget_tableName(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_SET(InitSql__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	for {
		var l_columnArray int64 = jm_toArray_0(jm_keySet_0(l_updatedKeyValuePairs))
		_ = l_columnArray
		if (jexc != 0) {
			break
		}
		var l_size int64 = jr_alen(l_columnArray)
		_ = l_size
		{
			var l_i int64 = 0
			_ = l_i
			var jfirst_N78372 bool = true
			_ = jfirst_N78372
			for {
				if (!jfirst_N78372) {
					l_i = ji((l_i + 1))
				}
				jfirst_N78372 = false
				if (!jt(jb((l_i < l_size)))) {
					break
				}
				var l_columnName int64 = jm_toString_0(jr_aget(l_columnArray, l_i))
				_ = l_columnName
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jgetf_SPACE(InitSql__uget_commonSeps(this)))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_columnName)
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, InitSql__uget_EQUAL_QUOTE(this))
				if (jexc != 0) {
					break
				}
				var l_columnValue int64 = jm_get_1__hS(l_updatedKeyValuePairs, l_columnName)
				_ = l_columnValue
				if (jexc != 0) {
					break
				}
				if jt(jb((l_columnValue == 0))) {
					l_columnValue = jgetf_EMPTY_STRING(InitSql__uget_stringUtil(this))
				} else {
				}
				jm_append_1(l_stringBuffer, jr_strOf(jm_getValue_1__hS(this, l_columnValue)))
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jgetf_CLOSE_QUOTE(InitSql__uget_sqlStrings(this)))
				if (jexc != 0) {
					break
				}
				if jt(jb((l_i < ji((l_size - 1))))) {
					jm_append_1__hS(l_stringBuffer, jgetf_COMMA(InitSql__uget_commonSeps(this)))
					if (jexc != 0) {
						break
					}
				}
			}
		}
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jgetf_WHERE(InitSql__uget_sqlStrings(this)))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, l_key)
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jgetf_EQUAL_QUOTE(InitSql__uget_sqlStrings(this)))
		if (jexc != 0) {
			break
		}
		jm_append_1(l_stringBuffer, jr_strOf(jm_getValue_1__hS(this, l_value)))
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, jgetf_CLOSE_QUOTE(InitSql__uget_sqlStrings(this)))
		if (jexc != 0) {
			break
		}
		var l_sqlStatement int64 = jm_toString_0(l_stringBuffer)
		_ = l_sqlStatement
		if (jexc != 0) {
			break
		}
		jm_executeSQLStatement_1__hS(this, l_sqlStatement)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_put_3__hSSS(jr_concat(InitSql__uget_SUCCESS_SQL_STATEMENT(this), l_sqlStatement), InitSql__uget_INIT_SQL(this), InitSql__uget_METHOD_UPDATE_WHERE(this))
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_putOE_4__hSSSU(jr_concat(InitSql__uget_FAILED_SQL_STATEMENT(this), jr_strOf(l_stringBuffer)), InitSql__uget_INIT_SQL(this), InitSql__uget_METHOD_UPDATE_WHERE(this), l_e)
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
func InitSql__m_insert_1__pO(this int64, p_values int64) int64 {
	var l_values int64 = p_values
	_ = l_values
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_INSERT_INTO(InitSql__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, InitSql__uget_tableName(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hU(l_stringBuffer, jgetf_VALUES(InitSql__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	for {
		var l_size int64 = jm_size_0(l_values)
		_ = l_size
		if (jexc != 0) {
			break
		}
		{
			var l_i int64 = 0
			_ = l_i
			var jfirst_N79780 bool = true
			_ = jfirst_N79780
			for {
				if (!jfirst_N79780) {
					l_i = ji((l_i + 1))
				}
				jfirst_N79780 = false
				if (!jt(jb((l_i < ji((l_size - 1)))))) {
					break
				}
				var l_value int64 = jm_getValue_1__hO(this, jm_get_1__hI(l_values, l_i))
				_ = l_value
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_value)
				if (jexc != 0) {
					break
				}
				jm_append_1__hS(l_stringBuffer, jgetf_SINGLE_QUOTE_COMMA_SEP(InitSql__uget_sqlStrings(this)))
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		var l_value int64 = jm_getValue_1__hO(this, jm_get_1__hI(l_values, ji((jm_size_0(l_values) - 1))))
		_ = l_value
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, l_value)
		if (jexc != 0) {
			break
		}
		jm_append_1__hS(l_stringBuffer, InitSql__uget_INSERT_END(this))
		if (jexc != 0) {
			break
		}
		var l_sqlStatement int64 = jm_toString_0(l_stringBuffer)
		_ = l_sqlStatement
		if (jexc != 0) {
			break
		}
		jm_executeSQLStatement_1__hS(this, l_sqlStatement)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_put_3__hSSS(jr_concat(InitSql__uget_SUCCESS_SQL_STATEMENT(this), l_sqlStatement), InitSql__uget_INIT_SQL(this), InitSql__uget_INSERT(this))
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_putOE_4__hSSSU(jr_concat(InitSql__uget_FAILED_SQL_STATEMENT(this), jm_toString_0(l_stringBuffer)), InitSql__uget_INIT_SQL(this), InitSql__uget_INSERT(this), l_e)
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
func InitSql__m_getValue_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	if jt(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), l_value)) {
		return jgetf_EMPTY_STRING(InitSql__uget_stringUtil(this))
	} else {
		return l_value
	}
	return 0
	return 0
}
func InitSql__m_executeSQLStatement_1__pS(this int64, p_statement int64) int64 {
	var l_statement int64 = p_statement
	_ = l_statement
	for {
		if jt(jb((InitSql__uget_conn(this) == 0))) {
			jm_initialize_0(this)
			if (jexc != 0) {
				break
			}
		}
		var l_stmt int64 = jm_createStatement_0(InitSql__uget_conn(this))
		_ = l_stmt
		if (jexc != 0) {
			break
		}
		jm_execute_1__hS(l_stmt, l_statement)
		if (jexc != 0) {
			break
		}
		var l_rset int64 = jm_getResultSet_0(l_stmt)
		_ = l_rset
		if (jexc != 0) {
			break
		}
		jm_close_0(l_stmt)
		if (jexc != 0) {
			break
		}
		return l_rset
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_SQLException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_putOE_4__hSSSU(jgetf_EXCEPTION(InitSql__uget_commonStrings(this)), InitSql__uget_INIT_SQL(this), jr_literal(&jls_821f2eb8ce52, "executeSQLStatement()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
		if (jexc != 0) {
			return 0
		}
	} else if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_putOE_4__hSSSU(jgetf_EXCEPTION(InitSql__uget_commonStrings(this)), InitSql__uget_INIT_SQL(this), jr_literal(&jls_821f2eb8ce52, "executeSQLStatement()"), l_e)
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
func InitSql__m_createConnection_0(this int64) int64 {
	for {
		if jt(jb((InitSql__uget_useridAndPassword(this) == 1))) {
			InitSql__uset_conn(this, DriverManager__s_getConnection_3__hSSS(jm_getUrl_0(InitSql__uget_databaseConnectionInfoInterface(this)), InitSql__uget_userid(this), InitSql__uget_password(this)))
			if (jexc != 0) {
				break
			}
		} else {
			InitSql__uset_conn(this, DriverManager__s_getConnection_1__hS(jm_getUrl_0(InitSql__uget_databaseConnectionInfoInterface(this))))
			if (jexc != 0) {
				break
			}
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_SQLException))) {
		var l_se int64 = jexc
		_ = l_se
		jexc = 0
		PreLogUtil__s_putOE_4__hSSSU(jgetf_EXCEPTION(InitSql__uget_commonStrings(this)), InitSql__uget_INIT_SQL(this), jr_literal(&jls_241fbc1536fc, "createConnection()"), l_se)
		if (jexc != 0) {
			return 0
		}
		jthrow(l_se)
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
func InitSql__m_initialize_0(this int64) int64 {
	for {
		for {
			var l_jdbcDriver int64 = jm_getJdbcDriver_0(InitSql__uget_databaseConnectionInfoInterface(this))
			_ = l_jdbcDriver
			if (jexc != 0) {
				break
			}
			PreLogUtil__s_put_3__hSSS(jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_97167d07c88d, "Loading DbConnnectionInfo: ")), jr_classNameOf(InitSql__uget_databaseConnectionInfoInterface(this))), jr_literal(&jls_bbf271ce8256, " Driver: ")), l_jdbcDriver)), InitSql__uget_INIT_SQL(this), jr_literal(&jls_2063adf338c9, "initialize()"))
			if (jexc != 0) {
				break
			}
			jm_newInstance_0(Class__s_forName_1__hS(l_jdbcDriver))
			if (jexc != 0) {
				break
			}
			break
		}
		if ((jexc != 0) && (jr_catch(jcid_Exception))) {
			var l_e int64 = jexc
			_ = l_e
			jexc = 0
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
				PreLogUtil__s_putOE_4__hSSSU(jr_concat(jr_literal(&jls_fe877d64446b, "LoadDriver Failed: "), jm_getJdbcDriver_0(InitSql__uget_databaseConnectionInfoInterface(this))), InitSql__uget_INIT_SQL(this), jr_literal(&jls_2063adf338c9, "initialize()"), l_e)
				if (jexc != 0) {
					break
				}
			}
			jthrow(l_e)
			if (jexc != 0) {
				break
			}
		}
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jb((InitSql__uget_userid(this) == 0))) && jt(jb((InitSql__uget_password(this) == 0)))))) {
			InitSql__uset_useridAndPassword(this, 1)
		}
		jm_createConnection_0(this)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_se int64 = jexc
		_ = l_se
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			PreLogUtil__s_putOE_4__hSSSU(jgetf_EXCEPTION(InitSql__uget_commonStrings(this)), InitSql__uget_INIT_SQL(this), jr_literal(&jls_2063adf338c9, "initialize()"), l_se)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_se)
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
func InitSql__m_getDatabaseConnectionInfoInterface_0(this int64) int64 {
	return InitSql__uget_databaseConnectionInfoInterface(this)
	return 0
	return 0
}
var jls_67d0156b6733 int64 = 0
var jls_d6b2337271d4 int64 = 0
var jls_4b87f96d3a1d int64 = 0
var jls_6b5ded300a0c int64 = 0
var jls_2cb9e6463b36 int64 = 0
var jls_d923f13ec2bc int64 = 0
var jls_2bc84411d553 int64 = 0
var jls_2ee7aeb47fb1 int64 = 0
var jls_1f71feda6ecf int64 = 0
var jls_7583c1dce39c int64 = 0
var jls_7057978b46a8 int64 = 0
var jls_d9653bd56f49 int64 = 0
var jls_7e73c1824666 int64 = 0
var jls_c078f7b1efe6 int64 = 0
var jls_821f2eb8ce52 int64 = 0
var jls_241fbc1536fc int64 = 0
var jls_97167d07c88d int64 = 0
var jls_bbf271ce8256 int64 = 0
var jls_2063adf338c9 int64 = 0
var jls_fe877d64446b int64 = 0

