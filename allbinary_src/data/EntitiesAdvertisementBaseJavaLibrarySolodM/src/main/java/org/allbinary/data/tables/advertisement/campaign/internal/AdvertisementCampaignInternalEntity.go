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
// jpackage org.allbinary.data.tables.advertisement.campaign.internal
// jclass AdvertisementCampaignInternalEntity extends AbSqlBean implements AdvertisementCampaignInternalEntityInterface
// jfield AdvertisementCampaignInternalEntity logUtil tableName
var AdvertisementCampaignInternalEntity__sinit int64 = 0
func AdvertisementCampaignInternalEntity__clinit() int64 {
	if (AdvertisementCampaignInternalEntity__sinit != 0) {
		return 0
	}
	AdvertisementCampaignInternalEntity__sinit = 1
	AbSqlBean__clinit()
	return 0
	return 0
}
func AdvertisementCampaignInternalEntity__initFields(this int64) int64 {
	AdvertisementCampaignInternalEntity__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AdvertisementCampaignInternalEntity__uset_tableName(this, jr_literal(&jls_6c0cd16b7070, "adCampaignInternal"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AdvertisementCampaignInternalEntity__init_0(this int64) int64 {
	AbSqlBean__init_1(this, UserDbInitInfo__new_0())
	if (jexc != 0) {
		return 0
	}
	AdvertisementCampaignInternalEntity__initFields(this)
	jm_setTableName_1__hS(this, AdvertisementCampaignInternalEntity__uget_tableName(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AdvertisementCampaignInternalEntity__new_0() int64 {
	AdvertisementCampaignInternalEntity__clinit()
	var this int64 = jnew(jcid_AdvertisementCampaignInternalEntity, jsize_AdvertisementCampaignInternalEntity)
	_ = this
	AdvertisementCampaignInternalEntity__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AdvertisementCampaignInternalEntity__m_delete_1__pS(this int64, p_value int64) int64 {
	var l_value int64 = p_value
	_ = l_value
	for {
		AbSqlBean__m_deleteWhere_2__hSS(this, jgetf_NAME(StoreFrontData__s_getInstance_0()), l_value)
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AdvertisementCampaignInternalEntity__uget_logUtil(this), jgetf_SUCCESS(AdvertisementCampaignInternalEntity__uget_commonStrings(this)), this, jgetf_delete(AdvertisementCampaignInternalEntity__uget_commonStrings(this)))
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
			jm_put_4__hSOSU(AdvertisementCampaignInternalEntity__uget_logUtil(this), jgetf_FAILURE(AdvertisementCampaignInternalEntity__uget_commonStrings(this)), this, jgetf_delete(AdvertisementCampaignInternalEntity__uget_commonStrings(this)), l_e)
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
func AdvertisementCampaignInternalEntity__m_getCampaignsInStore_1__pS(this int64, p_storeName int64) int64 {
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
		var jfirst_N74279 bool = true
		_ = jfirst_N74279
		for {
			if (!jfirst_N74279) {
				l_index = ji((l_index + 1))
			}
			jfirst_N74279 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_hashMap int64 = jm_get_1__hI(l_hashMapVector, l_index)
			_ = l_hashMap
			if (jexc != 0) {
				break
			}
			if jt(jb((l_hashMap != 0))) {
				jm_add_1__hO(l_vector, AdvertisementCampaign__new_1(l_hashMap))
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return AdvertisementCampaigns__new_1(l_vector)
	return 0
	return 0
}
func AdvertisementCampaignInternalEntity__m_get_2__pSS(this int64, p_storeName int64, p_name int64) int64 {
	var l_storeName int64 = p_storeName
	_ = l_storeName
	var l_name int64 = p_name
	_ = l_name
	var l_keysAndValues int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_keysAndValues
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_keysAndValues, jgetf_NAME(StoreFrontData__s_getInstance_0()), l_storeName)
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_keysAndValues, jgetf_NAME(AdvertisementCampaignData__s_getInstance_0()), l_name)
	if (jexc != 0) {
		return 0
	}
	var l_hashMap int64 = AbSqlBean__m_getRow_1__hO(this, l_keysAndValues)
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_hashMap != 0))) {
		return AdvertisementCampaign__new_1(l_hashMap)
	} else {
		return 0
	}
	return 0
	return 0
}
func AdvertisementCampaignInternalEntity__m_update_1__pO(this int64, p_updatedValues int64) int64 {
	var l_updatedValues int64 = p_updatedValues
	_ = l_updatedValues
	AbSqlBean__m_updateWhere_3__hSOO(this, jgetf_ID(jm_getInstance_0(EntryData__s_getInstance_0())), jm_get_1__hS(l_updatedValues, jgetf_ID(jm_getInstance_0(EntryData__s_getInstance_0()))), l_updatedValues)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AdvertisementCampaignInternalEntity__m_createTableStatement_0(this int64) int64 {
	var l_entryData int64 = jm_getInstance_0(EntryData__s_getInstance_0())
	_ = l_entryData
	if (jexc != 0) {
		return 0
	}
	var l_advertisementCampaignData int64 = AdvertisementCampaignData__s_getInstance_0()
	_ = l_advertisementCampaignData
	if (jexc != 0) {
		return 0
	}
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_CREATE_TABLE(AdvertisementCampaignInternalEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hU(l_stringBuffer, jm_getTableName_0(this))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(l_stringBuffer, jgetf_START(AdvertisementCampaignInternalEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(l_stringBuffer, jgetf_ID(l_entryData)), jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(AdvertisementCampaignInternalEntity__uget_sqlTypeStrings(this))), jgetf_NAME(StoreFrontData__s_getInstance_0())), jgetf_MAX_CHAR_COLUMN_NOT_NULL(AdvertisementCampaignInternalEntity__uget_sqlTypeStrings(this))), jgetf_NAME(l_advertisementCampaignData)), jgetf_MAX_CHAR_COLUMN_NOT_NULL(AdvertisementCampaignInternalEntity__uget_sqlTypeStrings(this))), jgetf_DESCRIPTION(l_advertisementCampaignData)), jgetf_MAX_CHAR_COLUMN_NOT_NULL(AdvertisementCampaignInternalEntity__uget_sqlTypeStrings(this))), jgetf_CONFIG(l_advertisementCampaignData)), jgetf_BLOB_NOT_NULL(AdvertisementCampaignInternalEntity__uget_sqlTypeStrings(this))), jgetf_START(TimeData__s_getInstance_0())), jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(AdvertisementCampaignInternalEntity__uget_sqlTypeStrings(this))), jgetf_END(TimeData__s_getInstance_0())), jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(AdvertisementCampaignInternalEntity__uget_sqlTypeStrings(this))), jgetf_TIMECREATED(l_entryData)), jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(AdvertisementCampaignInternalEntity__uget_sqlTypeStrings(this))), jgetf_LASTMODIFIED(l_entryData)), jgetf_MAX_BIG_INT_UNSIGNED_NOT_NULL(AdvertisementCampaignInternalEntity__uget_sqlTypeStrings(this))), jgetf_PRIMARY_KEY(AdvertisementCampaignInternalEntity__uget_sqlStrings(this))), jgetf_ID(l_entryData)), jgetf_END(AdvertisementCampaignInternalEntity__uget_sqlStrings(this)))
	if (jexc != 0) {
		return 0
	}
	return jm_toString_0(l_stringBuffer)
	return 0
	return 0
}
func AdvertisementCampaignInternalEntity__m_createTable_0(this int64) int64 {
	var l_returnStr int64 = AbSqlBean__m_createTable_1__hO(this, jm_createTableStatement_0(this))
	_ = l_returnStr
	if (jexc != 0) {
		return 0
	}
	return l_returnStr
	return 0
	return 0
}
func AdvertisementCampaignInternalEntity__m_dropTable_0(this int64) int64 {
	return AbSqlBean__m_dropTable_0(this)
	return 0
	return 0
}
func AdvertisementCampaignInternalEntity__m_insert_1__pO(this int64, p_values int64) int64 {
	var l_values int64 = p_values
	_ = l_values
	AbSqlBean__m_insert_1__hO(this, l_values)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_6c0cd16b7070 int64 = 0

