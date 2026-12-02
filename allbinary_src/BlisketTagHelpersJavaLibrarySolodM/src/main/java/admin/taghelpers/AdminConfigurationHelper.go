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
// jpackage admin.taghelpers
// jclass AdminConfigurationHelper extends BasicTable
// jfield AdminConfigurationHelper logUtil
var AdminConfigurationHelper__sinit int64 = 0
func AdminConfigurationHelper__clinit() int64 {
	if (AdminConfigurationHelper__sinit != 0) {
		return 0
	}
	AdminConfigurationHelper__sinit = 1
	BasicTable__clinit()
	return 0
	return 0
}
func AdminConfigurationHelper__initFields(this int64) int64 {
	AdminConfigurationHelper__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AdminConfigurationHelper__init_2(this int64, p_hashMap int64, p_pageContext int64) int64 {
	var l_hashMap int64 = p_hashMap
	_ = l_hashMap
	var l_pageContext int64 = p_pageContext
	_ = l_pageContext
	BasicTable__init_0(this)
	if (jexc != 0) {
		return 0
	}
	AdminConfigurationHelper__initFields(this)
	return 0
	return 0
}
func AdminConfigurationHelper__new_2(p_hashMap int64, p_pageContext int64) int64 {
	AdminConfigurationHelper__clinit()
	var this int64 = jnew(jcid_AdminConfigurationHelper, jsize_AdminConfigurationHelper)
	_ = this
	AdminConfigurationHelper__init_2(this, p_hashMap, p_pageContext)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AdminConfigurationHelper__m_create_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_83026d9ca491, "No Imp")
		_ = l_success
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AdminConfigurationHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_b1bea21ead14, "create()"))
			if (jexc != 0) {
				break
			}
		}
		return l_success
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_67466e628768, "Failed to create table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AdminConfigurationHelper__uget_logUtil(this), jgetf_EXCEPTION(AdminConfigurationHelper__uget_commonStrings(this)), this, jr_literal(&jls_b1bea21ead14, "create()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AdminConfigurationHelper__m_drop_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_83026d9ca491, "No Imp")
		_ = l_success
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AdminConfigurationHelper__uget_logUtil(this), l_success, this, jgetf_DROP(AdminConfigurationHelper__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		return l_success
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_36f88c344ab9, "Failed to drop table")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AdminConfigurationHelper__uget_logUtil(this), jgetf_EXCEPTION(AdminConfigurationHelper__uget_commonStrings(this)), this, jgetf_DROP(AdminConfigurationHelper__uget_commonStrings(this)), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AdminConfigurationHelper__m_restore_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_83026d9ca491, "No Imp")
		_ = l_success
		return l_success
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_360090edc7b3, "Failed to restore backup")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AdminConfigurationHelper__uget_logUtil(this), jgetf_EXCEPTION(AdminConfigurationHelper__uget_commonStrings(this)), this, jr_literal(&jls_9142d597c9f0, "restore()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AdminConfigurationHelper__m_backup_0(this int64) int64 {
	for {
		var l_success int64 = jr_literal(&jls_6cd32521ebb8, "Backup Successful")
		_ = l_success
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGS(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(AdminConfigurationHelper__uget_logUtil(this), l_success, this, jr_literal(&jls_7e3f277eb64b, "backup()"))
			if (jexc != 0) {
				break
			}
		}
		return l_success
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_error int64 = jr_literal(&jls_14fb5d966444, "Failed to make backup")
		_ = l_error
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_SQLTAGSERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(AdminConfigurationHelper__uget_logUtil(this), jgetf_EXCEPTION(AdminConfigurationHelper__uget_commonStrings(this)), this, jr_literal(&jls_7e3f277eb64b, "backup()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return l_error
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_83026d9ca491 int64 = 0
var jls_b1bea21ead14 int64 = 0
var jls_67466e628768 int64 = 0
var jls_36f88c344ab9 int64 = 0
var jls_360090edc7b3 int64 = 0
var jls_9142d597c9f0 int64 = 0
var jls_6cd32521ebb8 int64 = 0
var jls_7e3f277eb64b int64 = 0
var jls_14fb5d966444 int64 = 0

