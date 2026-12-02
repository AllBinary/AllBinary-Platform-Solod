// Generated Code Do Not Modify
// jpackage org.allbinary.game.input
// jclass PlatformKeyFactory extends Object
// jfield PlatformKeyFactory androidKeyFactory
var PlatformKeyFactory__sinit int64 = 0
var PlatformKeyFactory__sv_instance int64 = 0
func PlatformKeyFactory__sget_instance() int64 {
	PlatformKeyFactory__clinit()
	return PlatformKeyFactory__sv_instance
	return 0
}
func PlatformKeyFactory__sset_instance(v int64) int64 {
	PlatformKeyFactory__clinit()
	PlatformKeyFactory__sv_instance = v
	return v
	return 0
}
func PlatformKeyFactory__clinit() int64 {
	if (PlatformKeyFactory__sinit != 0) {
		return 0
	}
	PlatformKeyFactory__sinit = 1
	Object__clinit()
	PlatformKeyFactory__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
	return 0
	return 0
}
func PlatformKeyFactory__initFields(this int64) int64 {
	PlatformKeyFactory__uset_androidKeyFactory(this, ActivityFractureControllerUtilFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func PlatformKeyFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return PlatformKeyFactory__initFields(this)
	return 0
}
func PlatformKeyFactory__new_0() int64 {
	PlatformKeyFactory__clinit()
	var this int64 = jnew(jcid_PlatformKeyFactory, jsize_PlatformKeyFactory)
	_ = this
	PlatformKeyFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PlatformKeyFactory__s_getInstance_0() int64 {
	PlatformKeyFactory__clinit()
	if jt(jb((PlatformKeyFactory__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())))) {
		PlatformKeyFactory__sset_instance(PlatformKeyFactory__new_0())
		if (jexc != 0) {
			return 0
		}
	}
	return PlatformKeyFactory__sget_instance()
	return 0
	return 0
}
func PlatformKeyFactory__m_getString_1__pI(this int64, p_keyCode int64) int64 {
	var l_keyCode int64 = p_keyCode
	_ = l_keyCode
	return AndroidGameKey__s_getString_1__hI(l_keyCode)
	return 0
	return 0
}
func PlatformKeyFactory__m_isSubmission_1__pO(this int64, p_input int64) int64 {
	var l_input int64 = p_input
	_ = l_input
	return jm_isSubmission_1__hO(PlatformKeyFactory__uget_androidKeyFactory(this), l_input)
	return 0
	return 0
}
func PlatformKeyFactory__m_isDelete_1__pO(this int64, p_input int64) int64 {
	var l_input int64 = p_input
	_ = l_input
	return jm_isDelete_1__hO(PlatformKeyFactory__uget_androidKeyFactory(this), l_input)
	return 0
	return 0
}
func PlatformKeyFactory__m_isBackSpace_1__pO(this int64, p_input int64) int64 {
	var l_input int64 = p_input
	_ = l_input
	return jm_isBackSpace_1__hO(PlatformKeyFactory__uget_androidKeyFactory(this), l_input)
	return 0
	return 0
}
func PlatformKeyFactory__m_isLeft_1__pO(this int64, p_input int64) int64 {
	var l_input int64 = p_input
	_ = l_input
	return jm_isLeft_1__hO(PlatformKeyFactory__uget_androidKeyFactory(this), l_input)
	return 0
	return 0
}
func PlatformKeyFactory__m_isRight_1__pO(this int64, p_input int64) int64 {
	var l_input int64 = p_input
	_ = l_input
	return jm_isRight_1__hO(PlatformKeyFactory__uget_androidKeyFactory(this), l_input)
	return 0
	return 0
}
func PlatformKeyFactory__m_isUp_1__pO(this int64, p_input int64) int64 {
	var l_input int64 = p_input
	_ = l_input
	return jm_isUp_1__hO(PlatformKeyFactory__uget_androidKeyFactory(this), l_input)
	return 0
	return 0
}
func PlatformKeyFactory__m_isDown_1__pO(this int64, p_input int64) int64 {
	var l_input int64 = p_input
	_ = l_input
	return jm_isDown_1__hO(PlatformKeyFactory__uget_androidKeyFactory(this), l_input)
	return 0
	return 0
}
func PlatformKeyFactory__m_isEnter_1__pO(this int64, p_input int64) int64 {
	var l_input int64 = p_input
	_ = l_input
	return jm_isEnter_1__hO(PlatformKeyFactory__uget_androidKeyFactory(this), l_input)
	return 0
	return 0
}

