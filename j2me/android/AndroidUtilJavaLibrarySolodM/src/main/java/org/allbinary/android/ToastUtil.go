// Generated Code Do Not Modify
// jpackage org.allbinary.android
// jclass ToastUtil extends Object
// jfield ToastUtil logUtil
var ToastUtil__sinit int64 = 0
var ToastUtil__sv_instance int64 = 0
func ToastUtil__sget_instance() int64 {
	ToastUtil__clinit()
	return ToastUtil__sv_instance
	return 0
}
func ToastUtil__sset_instance(v int64) int64 {
	ToastUtil__clinit()
	ToastUtil__sv_instance = v
	return v
	return 0
}
func ToastUtil__clinit() int64 {
	if (ToastUtil__sinit != 0) {
		return 0
	}
	ToastUtil__sinit = 1
	Object__clinit()
	ToastUtil__sv_instance = ToastUtil__new_0()
	return 0
	return 0
}
func ToastUtil__initFields(this int64) int64 {
	ToastUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ToastUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return ToastUtil__initFields(this)
	return 0
}
func ToastUtil__new_0() int64 {
	ToastUtil__clinit()
	var this int64 = jnew(jcid_ToastUtil, jsize_ToastUtil)
	_ = this
	ToastUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ToastUtil__s_getInstance_0() int64 {
	ToastUtil__clinit()
	return ToastUtil__sget_instance()
	return 0
	return 0
}
func ToastUtil__m_makeToast_4__pOOSI(this int64, p_view int64, p_context int64, p_message int64, p_time int64) int64 {
	var l_view int64 = p_view
	_ = l_view
	var l_context int64 = p_context
	_ = l_context
	var l_message int64 = p_message
	_ = l_message
	var l_time int64 = p_time
	_ = l_time
	jm_post_1__hO(l_view, MakeToast__new_3(l_context, l_message, l_time))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass MakeToast extends Object implements Runnable
// jfield MakeToast context string time
// jouter MakeToast ToastUtil
var MakeToast__sinit int64 = 0
func MakeToast__clinit() int64 {
	if (MakeToast__sinit != 0) {
		return 0
	}
	MakeToast__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func MakeToast__initFields(this int64) int64 {
	return 0
	return 0
}
func ToastUtil__init_3(this int64, p_context int64, p_string int64, p_time int64) int64 {
	var l_context int64 = p_context
	_ = l_context
	var l_string int64 = p_string
	_ = l_string
	var l_time int64 = p_time
	_ = l_time
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ToastUtil__initFields(this)
	ToastUtil__uset_context(this, l_context)
	ToastUtil__uset_string(this, l_string)
	ToastUtil__uset_time(this, l_time)
	return 0
	return 0
}
func ToastUtil__new_3(p_context int64, p_string int64, p_time int64) int64 {
	ToastUtil__clinit()
	var this int64 = jnew(jcid_ToastUtil, jsize_ToastUtil)
	_ = this
	ToastUtil__init_3(this, p_context, p_string, p_time)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ToastUtil__m_run_0(this int64) int64 {
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	for {
		jm_show_0(Toast__s_makeText_3__hOSI(ToastUtil__uget_context(this), ToastUtil__uget_string(this), ToastUtil__uget_time(this)))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		jm_put_4__hSOSU(l_logUtil, jgetf_EXCEPTION(l_commonStrings), this, jgetf_RUN(l_commonStrings), l_e)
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

