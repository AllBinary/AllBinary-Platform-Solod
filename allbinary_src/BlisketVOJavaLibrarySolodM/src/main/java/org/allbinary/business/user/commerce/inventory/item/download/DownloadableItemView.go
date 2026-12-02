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
// jpackage org.allbinary.business.user.commerce.inventory.item.download
// jclass DownloadableItemView extends Object implements DomNodeInterface
// jfield DownloadableItemView logUtil commonStrings downloadableItem
var DownloadableItemView__sinit int64 = 0
func DownloadableItemView__clinit() int64 {
	if (DownloadableItemView__sinit != 0) {
		return 0
	}
	DownloadableItemView__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func DownloadableItemView__initFields(this int64) int64 {
	DownloadableItemView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	DownloadableItemView__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DownloadableItemView__init_1(this int64, p_downloadableItem int64) int64 {
	var l_downloadableItem int64 = p_downloadableItem
	_ = l_downloadableItem
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	DownloadableItemView__initFields(this)
	DownloadableItemView__uset_downloadableItem(this, l_downloadableItem)
	return 0
	return 0
}
func DownloadableItemView__new_1(p_downloadableItem int64) int64 {
	DownloadableItemView__clinit()
	var this int64 = jnew(jcid_DownloadableItemView, jsize_DownloadableItemView)
	_ = this
	DownloadableItemView__init_1(this, p_downloadableItem)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DownloadableItemView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_PRODUCTSEARCHLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
		jm_putF_3__hSOS(DownloadableItemView__uget_logUtil(this), jgetf_START(DownloadableItemView__uget_commonStrings(this)), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"))
		if (jexc != 0) {
			return 0
		}
	}
	var l_hashMap int64 = jm_toHashMap_0(DownloadableItemView__uget_downloadableItem(this))
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	var l_totalTime int64 = jm_longValue_0(jm_getValidTime_0(DownloadableItemView__uget_downloadableItem(this)))
	_ = l_totalTime
	if (jexc != 0) {
		return 0
	}
	var l_calendar int64 = Calendar__s_getInstance_0()
	_ = l_calendar
	if (jexc != 0) {
		return 0
	}
	var l_year int64 = jm_get_1__hI(l_calendar, Calendar__sget_YEAR())
	_ = l_year
	if (jexc != 0) {
		return 0
	}
	var l_month int64 = jm_get_1__hI(l_calendar, Calendar__sget_MONTH())
	_ = l_month
	if (jexc != 0) {
		return 0
	}
	var l_day int64 = jm_get_1__hI(l_calendar, Calendar__sget_DAY_OF_MONTH())
	_ = l_day
	if (jexc != 0) {
		return 0
	}
	var l_hour int64 = jm_get_1__hI(l_calendar, Calendar__sget_HOUR())
	_ = l_hour
	if (jexc != 0) {
		return 0
	}
	var l_minute int64 = jm_get_1__hI(l_calendar, Calendar__sget_MINUTE())
	_ = l_minute
	if (jexc != 0) {
		return 0
	}
	var l_second int64 = jm_get_1__hI(l_calendar, Calendar__sget_SECOND())
	_ = l_second
	if (jexc != 0) {
		return 0
	}
	jm_setTimeInMillis_1__hL(l_calendar, jladd(jm_getTimeInMillis_0(l_calendar), l_totalTime))
	if (jexc != 0) {
		return 0
	}
	var l_yearDelta int64 = jm_get_1__hI(l_calendar, Calendar__sget_YEAR())
	_ = l_yearDelta
	if (jexc != 0) {
		return 0
	}
	var l_monthDelta int64 = jm_get_1__hI(l_calendar, Calendar__sget_MONTH())
	_ = l_monthDelta
	if (jexc != 0) {
		return 0
	}
	var l_dayDelta int64 = jm_get_1__hI(l_calendar, Calendar__sget_DAY_OF_MONTH())
	_ = l_dayDelta
	if (jexc != 0) {
		return 0
	}
	var l_hourDelta int64 = jm_get_1__hI(l_calendar, Calendar__sget_HOUR())
	_ = l_hourDelta
	if (jexc != 0) {
		return 0
	}
	var l_minuteDelta int64 = jm_get_1__hI(l_calendar, Calendar__sget_MINUTE())
	_ = l_minuteDelta
	if (jexc != 0) {
		return 0
	}
	var l_secondDelta int64 = jm_get_1__hI(l_calendar, Calendar__sget_SECOND())
	_ = l_secondDelta
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSU(l_hashMap, DownloadItemData__sget_VALID_TIME_YEARS(), Integer__s_valueOf_1__hI(ji((l_yearDelta - l_year))))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSU(l_hashMap, DownloadItemData__sget_VALID_TIME_MONTHS(), Integer__s_valueOf_1__hI(ji((l_monthDelta - l_month))))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSU(l_hashMap, DownloadItemData__sget_VALID_TIME_DAYS(), Integer__s_valueOf_1__hI(ji((l_dayDelta - l_day))))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSU(l_hashMap, DownloadItemData__sget_VALID_TIME_HOURS(), Integer__s_valueOf_1__hI(ji((l_hourDelta - l_hour))))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSU(l_hashMap, DownloadItemData__sget_VALID_TIME_MINUTES(), Integer__s_valueOf_1__hI(ji((l_minuteDelta - l_minute))))
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSU(l_hashMap, DownloadItemData__sget_VALID_TIME_SECONDS(), Integer__s_valueOf_1__hI(ji((l_secondDelta - l_second))))
	if (jexc != 0) {
		return 0
	}
	var l_keySet int64 = jm_keySet_0(l_hashMap)
	_ = l_keySet
	if (jexc != 0) {
		return 0
	}
	var l_node int64 = jm_createElement_1__hS(l_document, DownloadItemData__sget_NAME())
	_ = l_node
	if (jexc != 0) {
		return 0
	}
	var l_stringUtil int64 = StringUtil__s_getInstance_0()
	_ = l_stringUtil
	if (jexc != 0) {
		return 0
	}
	var l_nameArray int64 = jm_toArray_0(l_keySet)
	_ = l_nameArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_nameArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N72093 bool = true
		_ = jfirst_N72093
		for {
			if (!jfirst_N72093) {
				l_index = ji((l_index + 1))
			}
			jfirst_N72093 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_name int64 = jr_aget(l_nameArray, l_index)
			_ = l_name
			if (jexc != 0) {
				break
			}
			var l_value int64 = jm_get_1__hS(l_hashMap, l_name)
			_ = l_value
			if (jexc != 0) {
				break
			}
			l_value = jm_getNonNull_1__hS(l_stringUtil, l_value)
			if (jexc != 0) {
				break
			}
			jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, l_name, l_value))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_node
	return 0
	return 0
}
func DownloadableItemView__m_toXmlDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func DownloadableItemView__m_view_0(this int64) int64 {
	return 0
	return 0
	return 0
}
var jls_8cdc0846775d int64 = 0

