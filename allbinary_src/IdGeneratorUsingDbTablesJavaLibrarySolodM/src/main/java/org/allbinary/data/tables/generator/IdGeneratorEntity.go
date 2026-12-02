//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2002 AllBinary 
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
// jpackage org.allbinary.data.tables.generator
// jclass IdGeneratorEntity extends AbSqlBean implements IdGeneratorEntityInterface
// jfield IdGeneratorEntity logUtil tableName tableData NAME VALUE
var IdGeneratorEntity__sinit int64 = 0
func IdGeneratorEntity__clinit() int64 {
	if (IdGeneratorEntity__sinit != 0) {
		return 0
	}
	IdGeneratorEntity__sinit = 1
	AbSqlBean__clinit()
	return 0
	return 0
}
func IdGeneratorEntity__initFields(this int64) int64 {
	IdGeneratorEntity__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	IdGeneratorEntity__uset_tableName(this, jr_literal(&jls_0477b85c2cdd, "idgenerator"))
	if (jexc != 0) {
		return 0
	}
	IdGeneratorEntity__uset_NAME(this, jr_literal(&jls_4c16e96bcf92, "NAME"))
	if (jexc != 0) {
		return 0
	}
	IdGeneratorEntity__uset_VALUE(this, jr_literal(&jls_e371e7390ca9, "VALUE"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func IdGeneratorEntity__init_0(this int64) int64 {
	AbSqlBean__init_1(this, UserDbInitInfo__new_0())
	if (jexc != 0) {
		return 0
	}
	IdGeneratorEntity__initFields(this)
	IdGeneratorEntity__uset_tableData(this, jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_CREATE_TABLE(IdGeneratorEntity__uget_sqlStrings(this))), IdGeneratorEntity__uget_tableName(this)), jgetf_START(IdGeneratorEntity__uget_sqlStrings(this))), IdGeneratorEntity__uget_NAME(this)), jgetf_MAX_CHAR_COLUMN_NOT_NULL(IdGeneratorEntity__uget_sqlTypeStrings(this))), IdGeneratorEntity__uget_VALUE(this)), jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(IdGeneratorEntity__uget_sqlTypeStrings(this))), jgetf_PRIMARY_KEY(IdGeneratorEntity__uget_sqlStrings(this))), IdGeneratorEntity__uget_NAME(this)), jgetf_END(IdGeneratorEntity__uget_sqlStrings(this)))))
	if (jexc != 0) {
		return 0
	}
	AbSqlBean__m_setTableName_1__hS(this, IdGeneratorEntity__uget_tableName(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func IdGeneratorEntity__new_0() int64 {
	IdGeneratorEntity__clinit()
	var this int64 = jnew(jcid_IdGeneratorEntity, jsize_IdGeneratorEntity)
	_ = this
	IdGeneratorEntity__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func IdGeneratorEntity__m_get_1__pS(this int64, p_name int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_keysAndValues int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_keysAndValues
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_keysAndValues, IdGeneratorEntity__uget_NAME(this), l_name)
	if (jexc != 0) {
		return 0
	}
	var l_hashMap int64 = AbSqlBean__m_getRow_1__hO(this, l_keysAndValues)
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_compareTo_1__hS((jm_get_1__hS(l_hashMap, IdGeneratorEntity__uget_NAME(this))), l_name) != 0))) {
		jthrow(Exception__new_1(jr_literal(&jls_4d99ea289536, "results do not match")))
		if (jexc != 0) {
			return 0
		}
	}
	var l_value int64 = jm_get_1__hS(l_hashMap, IdGeneratorEntity__uget_VALUE(this))
	_ = l_value
	if (jexc != 0) {
		return 0
	}
	return Long__s_parseLong_1__hS(l_value)
	return 0
	return 0
}
func IdGeneratorEntity__m_insert_1__pO(this int64, p_values int64) int64 {
	var l_values int64 = p_values
	_ = l_values
	for {
		AbSqlBean__m_insert_1__hO(this, l_values)
		if (jexc != 0) {
			break
		}
		jm_putF_3__hSOU(IdGeneratorEntity__uget_logUtil(this), jgetf_SUCCESS(IdGeneratorEntity__uget_commonStrings(this)), this, IdGeneratorEntity__uget_INSERT(this))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOUU(IdGeneratorEntity__uget_logUtil(this), jgetf_FAILURE(IdGeneratorEntity__uget_commonStrings(this)), this, IdGeneratorEntity__uget_INSERT(this), l_e)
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
func IdGeneratorEntity__m_delete_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	for {
		AbSqlBean__m_deleteWhere_2__hSS(this, IdGeneratorEntity__uget_NAME(this), l_value)
		if (jexc != 0) {
			break
		}
		jm_putF_3__hSOS(IdGeneratorEntity__uget_logUtil(this), jgetf_SUCCESS(IdGeneratorEntity__uget_commonStrings(this)), this, jgetf_delete(IdGeneratorEntity__uget_commonStrings(this)))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(IdGeneratorEntity__uget_logUtil(this), jgetf_FAILURE(IdGeneratorEntity__uget_commonStrings(this)), this, jgetf_delete(IdGeneratorEntity__uget_commonStrings(this)), l_e)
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
func IdGeneratorEntity__m_update_2__pSO(this int64, p_name int64, p_value int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_value int64 = p_value
	_ = l_value
	var l_map int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_map
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_map, IdGeneratorEntity__uget_NAME(this), l_name)
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_map, IdGeneratorEntity__uget_VALUE(this), jm_toString_0(l_value))
	if (jexc != 0) {
		return 0
	}
	jm_update_1__hO(this, l_map)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func IdGeneratorEntity__m_update_1__pO(this int64, p_hashMap int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	AbSqlBean__m_updateWhere_3__hSOO(this, IdGeneratorEntity__uget_NAME(this), jm_get_1__hS(l_hashMap, IdGeneratorEntity__uget_NAME(this)), l_hashMap)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func IdGeneratorEntity__m_createTable_0(this int64) int64 {
	var l_returnStr int64 = AbSqlBean__m_createTable_1__hS(this, IdGeneratorEntity__uget_tableData(this))
	_ = l_returnStr
	if (jexc != 0) {
		return 0
	}
	return l_returnStr
	return 0
	return 0
}
func IdGeneratorEntity__m_dropTable_0(this int64) int64 {
	return AbSqlBean__m_dropTable_0(this)
	return 0
	return 0
}
func IdGeneratorEntity__m_deleteWhere_2__pSS(this int64, p_key int64, p_value int64) int64 {
	var l_key int64 = p_key
	_ = l_key
	var l_value int64 = p_value
	_ = l_value
	AbSqlBean__m_deleteWhere_2__hSS(this, l_key, l_value)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_0477b85c2cdd int64 = 0
var jls_4c16e96bcf92 int64 = 0
var jls_e371e7390ca9 int64 = 0
var jls_4d99ea289536 int64 = 0

