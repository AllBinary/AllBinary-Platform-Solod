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
// jpackage org.allbinary.data.tables.workflow
// jclass WorkFlowEntity extends AbSqlBean implements WorkFlowEntityInterface
// jfield WorkFlowEntity logUtil abeClientInformation tableName METHOD_GET METHOD_UPDATE
var WorkFlowEntity__sinit int64 = 0
func WorkFlowEntity__clinit() int64 {
	if (WorkFlowEntity__sinit != 0) {
		return 0
	}
	WorkFlowEntity__sinit = 1
	AbSqlBean__clinit()
	return 0
	return 0
}
func WorkFlowEntity__initFields(this int64) int64 {
	WorkFlowEntity__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	WorkFlowEntity__uset_abeClientInformation(this, ServiceClientInformationInterfaceFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	WorkFlowEntity__uset_tableName(this, jr_literal(&jls_082028afd07b, "workflows"))
	if (jexc != 0) {
		return 0
	}
	WorkFlowEntity__uset_METHOD_GET(this, jr_literal(&jls_bf4510ae7a07, "get()"))
	if (jexc != 0) {
		return 0
	}
	WorkFlowEntity__uset_METHOD_UPDATE(this, jr_literal(&jls_d6b2337271d4, "update"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkFlowEntity__init_0(this int64) int64 {
	AbSqlBean__init_1(this, UserDbInitInfo__new_0())
	if (jexc != 0) {
		return 0
	}
	WorkFlowEntity__initFields(this)
	jm_setTableName_1__hS(this, WorkFlowEntity__uget_tableName(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WorkFlowEntity__new_0() int64 {
	WorkFlowEntity__clinit()
	var this int64 = jnew(jcid_WorkFlowEntity, jsize_WorkFlowEntity)
	_ = this
	WorkFlowEntity__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func WorkFlowEntity__m_insert_1__pO(this int64, p_values int64) int64 {
	var l_values int64 = p_values
	_ = l_values
	for {
		AbSqlBean__m_insert_1__hO(this, l_values)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOU(WorkFlowEntity__uget_logUtil(this), jgetf_SUCCESS(WorkFlowEntity__uget_commonStrings(this)), this, WorkFlowEntity__uget_INSERT(this))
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
			jm_put_4__hSOUU(WorkFlowEntity__uget_logUtil(this), jgetf_FAILURE(WorkFlowEntity__uget_commonStrings(this)), this, WorkFlowEntity__uget_INSERT(this), l_e)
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
func WorkFlowEntity__m_delete_2__pSS(this int64, p_name int64, p_storeName int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_storeName int64 = p_storeName
	_ = l_storeName
	for {
		var l_keysAndValues int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_keysAndValues
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_keysAndValues, jgetf_NAME(WorkFlowData__s_getInstance_0()), l_name)
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_keysAndValues, jgetf_NAME(StoreFrontData__s_getInstance_0()), l_storeName)
		if (jexc != 0) {
			break
		}
		AbSqlBean__m_deleteWhere_1__hO(this, l_keysAndValues)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(WorkFlowEntity__uget_logUtil(this), jgetf_SUCCESS(WorkFlowEntity__uget_commonStrings(this)), this, jgetf_delete(WorkFlowEntity__uget_commonStrings(this)))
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
			jm_put_4__hSOSU(WorkFlowEntity__uget_logUtil(this), jgetf_FAILURE(WorkFlowEntity__uget_commonStrings(this)), this, jgetf_delete(WorkFlowEntity__uget_commonStrings(this)), l_e)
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
func WorkFlowEntity__m_get_2__pSS(this int64, p_name int64, p_storeName int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_storeName int64 = p_storeName
	_ = l_storeName
	for {
		var l_keysAndValues int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_keysAndValues
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_keysAndValues, jgetf_NAME(WorkFlowData__s_getInstance_0()), l_name)
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_keysAndValues, jgetf_NAME(StoreFrontData__s_getInstance_0()), l_storeName)
		if (jexc != 0) {
			break
		}
		var l_hashMap int64 = AbSqlBean__m_getRow_1__hO(this, l_keysAndValues)
		_ = l_hashMap
		if (jexc != 0) {
			break
		}
		return jm_getInstance_2__hOO(DbWorkFlowFactory__s_getInstance_0(), WorkFlowEntity__uget_abeClientInformation(this), l_hashMap)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_LicensingException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(WorkFlowEntity__uget_logUtil(this), jgetf_FAILURE(WorkFlowEntity__uget_commonStrings(this)), this, WorkFlowEntity__uget_METHOD_GET(this), l_e)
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
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(WorkFlowEntity__uget_logUtil(this), jgetf_FAILURE(WorkFlowEntity__uget_commonStrings(this)), this, WorkFlowEntity__uget_METHOD_GET(this), l_e)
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
func WorkFlowEntity__m_get_1__pS(this int64, p_storeName int64) int64 {
	var l_storeName int64 = p_storeName
	_ = l_storeName
	for {
		var l_workFlowsVector int64 = BasicArrayListD__new_0()
		_ = l_workFlowsVector
		if (jexc != 0) {
			break
		}
		var l_keysAndValues int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_keysAndValues
		if (jexc != 0) {
			break
		}
		jm_put_2__hSS(l_keysAndValues, jgetf_NAME(StoreFrontData__s_getInstance_0()), l_storeName)
		if (jexc != 0) {
			break
		}
		var l_hashMapVector int64 = AbSqlBean__m_getRows_1__hO(this, l_keysAndValues)
		_ = l_hashMapVector
		if (jexc != 0) {
			break
		}
		var l_size int64 = jm_size_0(l_hashMapVector)
		_ = l_size
		if (jexc != 0) {
			break
		}
		{
			var l_i int64 = 0
			_ = l_i
			var jfirst_N75882 bool = true
			_ = jfirst_N75882
			for {
				if (!jfirst_N75882) {
					l_i = ji((l_i + 1))
				}
				jfirst_N75882 = false
				if (!jt(jb((l_i < l_size)))) {
					break
				}
				var l_workFlowHashMap int64 = jm_get_1__hI(l_hashMapVector, l_i)
				_ = l_workFlowHashMap
				if (jexc != 0) {
					break
				}
				if jt(jb((l_workFlowHashMap != 0))) {
					jm_add_1__hU(l_workFlowsVector, jm_getInstance_2__hOO(DbWorkFlowFactory__s_getInstance_0(), WorkFlowEntity__uget_abeClientInformation(this), l_workFlowHashMap))
					if (jexc != 0) {
						break
					}
				}
			}
		}
		if (jexc != 0) {
			break
		}
		return l_workFlowsVector
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(WorkFlowEntity__uget_logUtil(this), jgetf_FAILURE(WorkFlowEntity__uget_commonStrings(this)), this, WorkFlowEntity__uget_METHOD_GET(this), l_e)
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
func WorkFlowEntity__m_update_1__pO(this int64, p_updatedValues int64) int64 {
	var l_updatedValues int64 = p_updatedValues
	_ = l_updatedValues
	for {
		var l_wherekeysAndValues int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
		_ = l_wherekeysAndValues
		if (jexc != 0) {
			break
		}
		jm_put_2__hSO(l_wherekeysAndValues, jgetf_NAME(WorkFlowData__s_getInstance_0()), jm_get_1__hS(l_updatedValues, jgetf_NAME(WorkFlowData__s_getInstance_0())))
		if (jexc != 0) {
			break
		}
		jm_put_2__hSO(l_wherekeysAndValues, jgetf_NAME(StoreFrontData__s_getInstance_0()), jm_get_1__hS(l_updatedValues, jgetf_NAME(StoreFrontData__s_getInstance_0())))
		if (jexc != 0) {
			break
		}
		AbSqlBean__m_updateWhere_2__hOO(this, l_wherekeysAndValues, l_updatedValues)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(WorkFlowEntity__uget_logUtil(this), jgetf_FAILURE(WorkFlowEntity__uget_commonStrings(this)), this, WorkFlowEntity__uget_METHOD_UPDATE(this), l_e)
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
func WorkFlowEntity__m_createTableStatement_0(this int64) int64 {
	var l_workFlowData int64 = WorkFlowData__s_getInstance_0()
	_ = l_workFlowData
	if (jexc != 0) {
		return 0
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(l_stringBuffer, jgetf_CREATE_TABLE(WorkFlowEntity__uget_sqlStrings(this))), WorkFlowEntity__uget_tableName(this)), jgetf_START(WorkFlowEntity__uget_sqlStrings(this))), jgetf_NAME(l_workFlowData)), jgetf_MAX_CHAR_COLUMN_NOT_NULL(WorkFlowEntity__uget_sqlTypeStrings(this))), jgetf_NAME(StoreFrontData__s_getInstance_0())), jgetf_MAX_CHAR_COLUMN_NOT_NULL(WorkFlowEntity__uget_sqlTypeStrings(this))), DynamicObjectData__sget_NAME()), jgetf_MAX_CHAR_COLUMN_NOT_NULL(WorkFlowEntity__uget_sqlTypeStrings(this))), jgetf_DATA(l_workFlowData)), jgetf_BLOB_NOT_NULL(WorkFlowEntity__uget_sqlTypeStrings(this))), jgetf_TIMECREATED(EntryData__s_getInstance_0())), jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(WorkFlowEntity__uget_sqlTypeStrings(this))), jgetf_LASTMODIFIED(EntryData__s_getInstance_0())), jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(WorkFlowEntity__uget_sqlTypeStrings(this))), jgetf_PRIMARY_KEY(WorkFlowEntity__uget_sqlStrings(this))), jgetf_NAME(l_workFlowData)), jgetf_END(WorkFlowEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func WorkFlowEntity__m_createTable_0(this int64) int64 {
	return AbSqlBean__m_createTable_1__hO(this, jm_createTableStatement_0(this))
	return 0
	return 0
}
func WorkFlowEntity__m_dropTable_0(this int64) int64 {
	return AbSqlBean__m_dropTable_0(this)
	return 0
	return 0
}
var jls_082028afd07b int64 = 0
var jls_bf4510ae7a07 int64 = 0
var jls_d6b2337271d4 int64 = 0

