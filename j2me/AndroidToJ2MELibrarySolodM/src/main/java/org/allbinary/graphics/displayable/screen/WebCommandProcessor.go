//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2022 AllBinary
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
// jpackage org.allbinary.graphics.displayable.screen
// jclass WebCommandProcessor extends Object
// jfield WebCommandProcessor logUtil aboutCommandProcessor WEB_VIEW_ACTIVITY list
var WebCommandProcessor__sinit int64 = 0
var WebCommandProcessor__sv_instance int64 = 0
func WebCommandProcessor__sget_instance() int64 {
	WebCommandProcessor__clinit()
	return WebCommandProcessor__sv_instance
	return 0
}
func WebCommandProcessor__sset_instance(v int64) int64 {
	WebCommandProcessor__clinit()
	WebCommandProcessor__sv_instance = v
	return v
	return 0
}
func WebCommandProcessor__clinit() int64 {
	if (WebCommandProcessor__sinit != 0) {
		return 0
	}
	WebCommandProcessor__sinit = 1
	Object__clinit()
	WebCommandProcessor__sv_instance = WebCommandProcessor__new_0()
	return 0
	return 0
}
func WebCommandProcessor__initFields(this int64) int64 {
	WebCommandProcessor__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	WebCommandProcessor__uset_aboutCommandProcessor(this, AboutCommandProcessor__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	WebCommandProcessor__uset_WEB_VIEW_ACTIVITY(this, jr_literal(&jls_d4470400fbee, "org.allbinary.android.activity.WebViewActivity"))
	if (jexc != 0) {
		return 0
	}
	WebCommandProcessor__uset_list(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func WebCommandProcessor__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return WebCommandProcessor__initFields(this)
	return 0
}
func WebCommandProcessor__new_0() int64 {
	WebCommandProcessor__clinit()
	var this int64 = jnew(jcid_WebCommandProcessor, jsize_WebCommandProcessor)
	_ = this
	WebCommandProcessor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func WebCommandProcessor__s_getInstance_0() int64 {
	WebCommandProcessor__clinit()
	return WebCommandProcessor__sget_instance()
	return 0
	return 0
}
func WebCommandProcessor__m_process_3__pOOO(this int64, p_midletCommandListener int64, p_command int64, p_canvas int64) int64 {
	var l_midletCommandListener int64 = p_midletCommandListener
	_ = l_midletCommandListener
	var l_command int64 = p_command
	_ = l_command
	var l_canvas int64 = p_canvas
	_ = l_canvas
	for {
		var l_context int64 = jm_getContext_0(WebCommandProcessor__uget_aboutCommandProcessor(this))
		_ = l_context
		if (jexc != 0) {
			break
		}
		var l_intent int64 = Intent__new_2(l_context, jm_loadClass_1__hS(jm_getClassClassLoader_1__hO(TsUtil__s_getInstance_0(), this), WebCommandProcessor__uget_WEB_VIEW_ACTIVITY(this)))
		_ = l_intent
		if (jexc != 0) {
			break
		}
		jm_putExtra_2__hSO(l_intent, jgetf_URL(WebCommandProcessor__uget_aboutCommandProcessor(this)), jm_removeAt_1__hI(WebCommandProcessor__uget_list(this), 0))
		if (jexc != 0) {
			break
		}
		jm_setFlags_1__hU(l_intent, Intent__sget_FLAG_ACTIVITY_NEW_TASK())
		if (jexc != 0) {
			break
		}
		jm_startActivity_1__hO(l_context, l_intent)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_ClassNotFoundException))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		jm_put_4__hSOSU(WebCommandProcessor__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_15759fc5190a, "process"), l_e)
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
var jls_d4470400fbee int64 = 0
var jls_15759fc5190a int64 = 0

