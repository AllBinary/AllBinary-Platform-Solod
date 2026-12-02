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
// jpackage org.allbinary.data.tables.advertisement
// jclass AdvertisementsEntity extends AbSqlBean implements AdvertisementsEntityInterface
// jfield AdvertisementsEntity logUtil tableName _INDEX
var AdvertisementsEntity__sinit int64 = 0
func AdvertisementsEntity__clinit() int64 {
	if (AdvertisementsEntity__sinit != 0) {
		return 0
	}
	AdvertisementsEntity__sinit = 1
	AbSqlBean__clinit()
	return 0
	return 0
}
func AdvertisementsEntity__initFields(this int64) int64 {
	AdvertisementsEntity__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AdvertisementsEntity__uset_tableName(this, jr_literal(&jls_c81c1fd201ec, "advertisements"))
	if (jexc != 0) {
		return 0
	}
	AdvertisementsEntity__uset__INDEX(this, jr_literal(&jls_7d1747b738c9, "_index"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AdvertisementsEntity__init_0(this int64) int64 {
	AbSqlBean__init_1(this, UserDbInitInfo__new_0())
	if (jexc != 0) {
		return 0
	}
	AdvertisementsEntity__initFields(this)
	jm_setTableName_1__hS(this, AdvertisementsEntity__uget_tableName(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AdvertisementsEntity__new_0() int64 {
	AdvertisementsEntity__clinit()
	var this int64 = jnew(jcid_AdvertisementsEntity, jsize_AdvertisementsEntity)
	_ = this
	AdvertisementsEntity__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AdvertisementsEntity__m_delete_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	for {
		AbSqlBean__m_deleteWhere_2__hSS(this, jgetf_ID(EntryData__s_getInstance_0()), l_value)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AdvertisementsEntity__uget_logUtil(this), jgetf_SUCCESS(AdvertisementsEntity__uget_commonStrings(this)), this, jgetf_delete(AdvertisementsEntity__uget_commonStrings(this)))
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
			jm_put_4__hSOSU(AdvertisementsEntity__uget_logUtil(this), jgetf_FAILURE(AdvertisementsEntity__uget_commonStrings(this)), this, jgetf_delete(AdvertisementsEntity__uget_commonStrings(this)), l_e)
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
func AdvertisementsEntity__m_get_1__pS(this int64, p_storeName int64) int64 {
	var l_storeName int64 = p_storeName
	_ = l_storeName
	var l_keysAndValues int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_keysAndValues
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_keysAndValues, jgetf_NAME(StoreFrontData__s_getInstance_0()), l_storeName)
	if (jexc != 0) {
		return 0
	}
	var l_hashMapVector int64 = AbSqlBean__m_getRows_1__hO(this, l_keysAndValues)
	_ = l_hashMapVector
	if (jexc != 0) {
		return 0
	}
	var l_vector int64 = BasicArrayListD__new_0()
	_ = l_vector
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_hashMapVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N74112 bool = true
		_ = jfirst_N74112
		for {
			if (!jfirst_N74112) {
				l_index = ji((l_index + 1))
			}
			jfirst_N74112 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_hashMap int64 = jm_get_1__hI(l_hashMapVector, l_index)
			_ = l_hashMap
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_vector
	return 0
	return 0
}
func AdvertisementsEntity__m_get_2__pSS(this int64, p_storeName int64, p_advertismentName int64) int64 {
	var l_storeName int64 = p_storeName
	_ = l_storeName
	var l_advertismentName int64 = p_advertismentName
	_ = l_advertismentName
	var l_keysAndValues int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_keysAndValues
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_keysAndValues, jgetf_NAME(StoreFrontData__s_getInstance_0()), l_storeName)
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_keysAndValues, jgetf_NAME(AdvertisementData__s_getInstance_0()), l_advertismentName)
	if (jexc != 0) {
		return 0
	}
	var l_hashMap int64 = AbSqlBean__m_getRow_1__hO(this, l_keysAndValues)
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
	return 0
}
func AdvertisementsEntity__m_createTableStatement_0(this int64) int64 {
	var l_advertisementData int64 = AdvertisementData__s_getInstance_0()
	_ = l_advertisementData
	if (jexc != 0) {
		return 0
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_CREATE_TABLE(AdvertisementsEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hU(l_stringBuffer, jm_getTableName_0(this)), jgetf_START(AdvertisementsEntity__uget_sqlStrings(this))), jgetf_NAME(l_advertisementData)), AdvertisementsEntity__uget__INDEX(this)), jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(AdvertisementsEntity__uget_sqlTypeStrings(this))), jgetf_NAME(l_advertisementData)), jgetf_MAX_CHAR_COLUMN_NOT_NULL(AdvertisementsEntity__uget_sqlTypeStrings(this))), jgetf_NAME(StoreFrontData__s_getInstance_0())), jgetf_MAX_CHAR_COLUMN_NOT_NULL(AdvertisementsEntity__uget_sqlTypeStrings(this))), jgetf_DESCRIPTION(l_advertisementData)), jgetf_MAX_CHAR_COLUMN_NOT_NULL(AdvertisementsEntity__uget_sqlTypeStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(l_stringBuffer, DynamicObjectData__sget_NAME()), jgetf_MAX_CHAR_COLUMN_NOT_NULL(AdvertisementsEntity__uget_sqlTypeStrings(this))), jgetf_TIMECREATED(EntryData__s_getInstance_0())), jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(AdvertisementsEntity__uget_sqlTypeStrings(this))), jgetf_LASTMODIFIED(EntryData__s_getInstance_0())), jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(AdvertisementsEntity__uget_sqlTypeStrings(this))), jgetf_PRIMARY_KEY(AdvertisementsEntity__uget_sqlStrings(this))), jgetf_NAME(l_advertisementData)), jgetf_END(AdvertisementsEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func AdvertisementsEntity__m_createTable_0(this int64) int64 {
	var l_returnStr int64 = AbSqlBean__m_createTable_1__hO(this, jm_createTableStatement_0(this))
	_ = l_returnStr
	if (jexc != 0) {
		return 0
	}
	return l_returnStr
	return 0
	return 0
}
func AdvertisementsEntity__m_update_1__pO(this int64, p_updatedValues int64) int64 {
	var l_updatedValues int64 = p_updatedValues
	_ = l_updatedValues
	AbSqlBean__m_updateWhere_3__hSOO(this, jgetf_ID(EntryData__s_getInstance_0()), jm_get_1__hS(l_updatedValues, jgetf_ID(EntryData__s_getInstance_0())), l_updatedValues)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AdvertisementsEntity__m_dropTable_0(this int64) int64 {
	return AbSqlBean__m_dropTable_0(this)
	return 0
	return 0
}
func AdvertisementsEntity__m_insert_1__pO(this int64, p_values int64) int64 {
	var l_values int64 = p_values
	_ = l_values
	AbSqlBean__m_insert_1__hO(this, l_values)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_c81c1fd201ec int64 = 0
var jls_7d1747b738c9 int64 = 0

