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
// jpackage org.allbinary.business.context.modules.storefront.statistics.users
// jclass StoreFrontUsersStatistics extends Object implements StoreFrontUsersStatisticsInterface
// jfield StoreFrontUsersStatistics totalNumberOfUsers totalUsersByRoleHashMap
var StoreFrontUsersStatistics__sinit int64 = 0
func StoreFrontUsersStatistics__clinit() int64 {
	if (StoreFrontUsersStatistics__sinit != 0) {
		return 0
	}
	StoreFrontUsersStatistics__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func StoreFrontUsersStatistics__initFields(this int64) int64 {
	return 0
	return 0
}
func StoreFrontUsersStatistics__init_1(this int64, p_storeFrontInterface int64) int64 {
	var l_storeFrontInterface int64 = p_storeFrontInterface
	_ = l_storeFrontInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	StoreFrontUsersStatistics__initFields(this)
	StoreFrontUsersStatistics__uset_totalUsersByRoleHashMap(this, jm_createHashMap_0(StdUtil__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	var l_userEntityInterface int64 = UserEntityFactory__s_getInstance_0()
	_ = l_userEntityInterface
	if (jexc != 0) {
		return 0
	}
	var l_userVector int64 = jm_getCustomers_0(l_userEntityInterface)
	_ = l_userVector
	if (jexc != 0) {
		return 0
	}
	StoreFrontUsersStatistics__uset_totalNumberOfUsers(this, Long__new_1(jm_size_0(l_userVector)))
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_userVector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70029 bool = true
		_ = jfirst_N70029
		for {
			if (!jfirst_N70029) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70029 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_userInterface int64 = jm_get_1__hI(l_userVector, l_index)
			_ = l_userInterface
			if (jexc != 0) {
				break
			}
			var l_nextUserRole int64 = jm_getRole_0(l_userInterface)
			_ = l_nextUserRole
			if (jexc != 0) {
				break
			}
			var l_currentNumberOfUsersForRole int64 = jm_getNewTotal_1__hO(this, l_nextUserRole)
			_ = l_currentNumberOfUsersForRole
			if (jexc != 0) {
				break
			}
			jm_put_2__hOO(StoreFrontUsersStatistics__uget_totalUsersByRoleHashMap(this), l_nextUserRole, l_currentNumberOfUsersForRole)
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func StoreFrontUsersStatistics__new_1(p_storeFrontInterface int64) int64 {
	StoreFrontUsersStatistics__clinit()
	var this int64 = jnew(jcid_StoreFrontUsersStatistics, jsize_StoreFrontUsersStatistics)
	_ = this
	StoreFrontUsersStatistics__init_1(this, p_storeFrontInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func StoreFrontUsersStatistics__m_getNewTotal_1__pO(this int64, p_userRole int64) int64 {
	var l_userRole int64 = p_userRole
	_ = l_userRole
	var l_numberOfUsersForRoleLong int64 = jm_get_1__hO(StoreFrontUsersStatistics__uget_totalUsersByRoleHashMap(this), l_userRole)
	_ = l_numberOfUsersForRoleLong
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_numberOfUsersForRoleLong == 0))) {
		l_numberOfUsersForRoleLong = Long__new_1(0)
		if (jexc != 0) {
			return 0
		}
	}
	return Long__new_1(jladd(jm_longValue_0(l_numberOfUsersForRoleLong), 1))
	return 0
	return 0
}
func StoreFrontUsersStatistics__m_getNumberOfUsers_0(this int64) int64 {
	return StoreFrontUsersStatistics__uget_totalNumberOfUsers(this)
	return 0
	return 0
}
func StoreFrontUsersStatistics__m_getNumberOfUsersByRole_1__pS(this int64, p_role int64) int64 {
	var l_role int64 = p_role
	_ = l_role
	var l_totalForRole int64 = jm_get_1__hS(StoreFrontUsersStatistics__uget_totalUsersByRoleHashMap(this), l_role)
	_ = l_totalForRole
	if (jexc != 0) {
		return 0
	}
	return l_totalForRole
	return 0
	return 0
}
func StoreFrontUsersStatistics__m_toHashMap_0(this int64) int64 {
	var l_hashMap int64 = jm_createHashMap_0(StdUtil__s_getInstance_0())
	_ = l_hashMap
	if (jexc != 0) {
		return 0
	}
	jm_put_2__hSS(l_hashMap, jgetf_NUMBEROFUSERS(StoreFrontUsersStatisticsData__s_getInstance_0()), jm_toString_0(jm_getNumberOfUsers_0(this)))
	if (jexc != 0) {
		return 0
	}
	var l_setOfUserRoles int64 = jm_keySet_0(StoreFrontUsersStatistics__uget_totalUsersByRoleHashMap(this))
	_ = l_setOfUserRoles
	if (jexc != 0) {
		return 0
	}
	var l_nextUserRole int64 = 0
	_ = l_nextUserRole
	var l_userRoleArray int64 = jm_toArray_0(l_setOfUserRoles)
	_ = l_userRoleArray
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jr_alen(l_userRoleArray)
	_ = l_size
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N71049 bool = true
		_ = jfirst_N71049
		for {
			if (!jfirst_N71049) {
				l_index = ji((l_index + 1))
			}
			jfirst_N71049 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			l_nextUserRole = jr_aget(l_userRoleArray, l_index)
			if (jexc != 0) {
				break
			}
			var l_totalForRole int64 = jm_get_1__hO(StoreFrontUsersStatistics__uget_totalUsersByRoleHashMap(this), l_nextUserRole)
			_ = l_totalForRole
			if (jexc != 0) {
				break
			}
			jm_put_2__hSS(l_hashMap, jm_toString_0(l_nextUserRole), jm_toString_0(l_totalForRole))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return l_hashMap
	return 0
	return 0
}
func StoreFrontUsersStatistics__m_toVector_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func StoreFrontUsersStatistics__m_getKey_0(this int64) int64 {
	return 0
	return 0
	return 0
}

