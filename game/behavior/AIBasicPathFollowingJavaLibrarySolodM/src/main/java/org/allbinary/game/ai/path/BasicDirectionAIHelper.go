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
// jpackage org.allbinary.game.ai.path
// jclass BasicDirectionAIHelper extends Object
// jfield BasicDirectionAIHelper name angleInfo
var BasicDirectionAIHelper__sinit int64 = 0
func BasicDirectionAIHelper__clinit() int64 {
	if (BasicDirectionAIHelper__sinit != 0) {
		return 0
	}
	BasicDirectionAIHelper__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func BasicDirectionAIHelper__initFields(this int64) int64 {
	return 0
	return 0
}
func BasicDirectionAIHelper__init_2(this int64, p_name int64, p_angleInfo int64) int64 {
	var l_name int64 = p_name
	_ = l_name
	var l_angleInfo int64 = p_angleInfo
	_ = l_angleInfo
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicDirectionAIHelper__initFields(this)
	BasicDirectionAIHelper__uset_name(this, l_name)
	BasicDirectionAIHelper__uset_angleInfo(this, l_angleInfo)
	return 0
	return 0
}
func BasicDirectionAIHelper__new_2(p_name int64, p_angleInfo int64) int64 {
	BasicDirectionAIHelper__clinit()
	var this int64 = jnew(jcid_BasicDirectionAIHelper, jsize_BasicDirectionAIHelper)
	_ = this
	BasicDirectionAIHelper__init_2(this, p_name, p_angleInfo)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicDirectionAIHelper__m_turnAI_1__pI(this int64, p_frame int64) int64 {
	var l_frame int64 = p_frame
	_ = l_frame
	var l_keyDirection int64 = ((-1))
	_ = l_keyDirection
	var l_directionAngle int64 = jm_getFrameAngle_1__hI(jm_getAngleIncrementInfo_0(BasicDirectionAIHelper__uget_angleInfo(this)), l_frame)
	_ = l_directionAngle
	if (jexc != 0) {
		return 0
	}
	var l_angle int64 = jm_getAngle_0(BasicDirectionAIHelper__uget_angleInfo(this))
	_ = l_angle
	if (jexc != 0) {
		return 0
	}
	var l_degrees int64 = jr_iabs(ji((l_directionAngle - l_angle)))
	_ = l_degrees
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_degrees < 180))) {
		if jt(jb((l_angle > l_directionAngle))) {
			l_keyDirection = Canvas__sget_LEFT()
		} else if jt(jb((l_angle < l_directionAngle))) {
			l_keyDirection = Canvas__sget_RIGHT()
		}
	} else {
		if jt(jb((l_angle > l_directionAngle))) {
			l_keyDirection = Canvas__sget_RIGHT()
		} else if jt(jb((l_angle < l_directionAngle))) {
			l_keyDirection = Canvas__sget_LEFT()
		}
	}
	return l_keyDirection
	return 0
	return 0
}
func BasicDirectionAIHelper__m_getAIKeyPressed_1__pO(this int64, p_frame int64) int64 {
	var l_frame int64 = p_frame
	_ = l_frame
	var l_angle int64 = jr_i16(jm_getFrameAngle_1__hI(jm_getAngleIncrementInfo_0(BasicDirectionAIHelper__uget_angleInfo(this)), jm_intValue_0(l_frame)))
	_ = l_angle
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jm_getAngle_0(BasicDirectionAIHelper__uget_angleInfo(this)) != l_angle))) {
		return jm_turnAI_1__hI(this, jm_intValue_0(l_frame))
	} else {
		return Canvas__sget_UP()
	}
	return 0
	return 0
}
func BasicDirectionAIHelper__m_getAIKeyPressedFromDirection_1__pO(this int64, p_geographicMapDirectionData int64) int64 {
	var l_geographicMapDirectionData int64 = p_geographicMapDirectionData
	_ = l_geographicMapDirectionData
	var l_keyDirection int64 = ((-1))
	_ = l_keyDirection
	var l_angleIncrementInfo int64 = jm_getAngleIncrementInfo_0(BasicDirectionAIHelper__uget_angleInfo(this))
	_ = l_angleIncrementInfo
	if (jexc != 0) {
		return 0
	}
	var l_directionFactory int64 = DirectionFactory__s_getInstance_0()
	_ = l_directionFactory
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_geographicMapDirectionData == jgetf_DOWN(l_directionFactory)))) {
		l_keyDirection = jm_getAIKeyPressed_1__hU(this, jgetf_DOWN_FRAME(l_angleIncrementInfo))
		if (jexc != 0) {
			return 0
		}
	} else if jt(jb((l_geographicMapDirectionData == jgetf_UP(l_directionFactory)))) {
		l_keyDirection = jm_getAIKeyPressed_1__hU(this, jgetf_UP_FRAME(l_angleIncrementInfo))
		if (jexc != 0) {
			return 0
		}
	} else if jt(jb((l_geographicMapDirectionData == jgetf_LEFT(l_directionFactory)))) {
		l_keyDirection = jm_getAIKeyPressed_1__hU(this, jgetf_LEFT_FRAME(l_angleIncrementInfo))
		if (jexc != 0) {
			return 0
		}
	} else if jt(jb((l_geographicMapDirectionData == jgetf_RIGHT(l_directionFactory)))) {
		l_keyDirection = jm_getAIKeyPressed_1__hU(this, jgetf_RIGHT_FRAME(l_angleIncrementInfo))
		if (jexc != 0) {
			return 0
		}
	}
	return l_keyDirection
	return 0
	return 0
}
func BasicDirectionAIHelper__m_getAngleInfoP_0(this int64) int64 {
	return BasicDirectionAIHelper__uget_angleInfo(this)
	return 0
	return 0
}
func BasicDirectionAIHelper__m_getName_0(this int64) int64 {
	return BasicDirectionAIHelper__uget_name(this)
	return 0
	return 0
}

