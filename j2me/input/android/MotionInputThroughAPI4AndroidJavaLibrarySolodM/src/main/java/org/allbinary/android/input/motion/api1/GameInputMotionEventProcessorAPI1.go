//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2009 AllBinary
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
// jpackage org.allbinary.android.input.motion.api1
// jclass GameInputMotionEventProcessorAPI1 extends BaseGameInputMotionEventProcessor
// jfield GameInputMotionEventProcessorAPI1 logUtil motionRecognizer
var GameInputMotionEventProcessorAPI1__sinit int64 = 0
var GameInputMotionEventProcessorAPI1__sv_instance int64 = 0
func GameInputMotionEventProcessorAPI1__sget_instance() int64 {
	GameInputMotionEventProcessorAPI1__clinit()
	return GameInputMotionEventProcessorAPI1__sv_instance
	return 0
}
func GameInputMotionEventProcessorAPI1__sset_instance(v int64) int64 {
	GameInputMotionEventProcessorAPI1__clinit()
	GameInputMotionEventProcessorAPI1__sv_instance = v
	return v
	return 0
}
func GameInputMotionEventProcessorAPI1__clinit() int64 {
	if (GameInputMotionEventProcessorAPI1__sinit != 0) {
		return 0
	}
	GameInputMotionEventProcessorAPI1__sinit = 1
	BaseGameInputMotionEventProcessor__clinit()
	GameInputMotionEventProcessorAPI1__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
	return 0
	return 0
}
func GameInputMotionEventProcessorAPI1__initFields(this int64) int64 {
	GameInputMotionEventProcessorAPI1__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	GameInputMotionEventProcessorAPI1__uset_motionRecognizer(this, AllMotionRecognizer__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func GameInputMotionEventProcessorAPI1__s_getInstance_0() int64 {
	GameInputMotionEventProcessorAPI1__clinit()
	if jt(jb((GameInputMotionEventProcessorAPI1__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())))) {
		GameInputMotionEventProcessorAPI1__sset_instance(GameInputMotionEventProcessorAPI1__new_0())
		if (jexc != 0) {
			return 0
		}
	}
	return GameInputMotionEventProcessorAPI1__sget_instance()
	return 0
	return 0
}
func GameInputMotionEventProcessorAPI1__init_0(this int64) int64 {
	BaseGameInputMotionEventProcessor__init_0(this)
	if (jexc != 0) {
		return 0
	}
	GameInputMotionEventProcessorAPI1__initFields(this)
	return 0
	return 0
}
func GameInputMotionEventProcessorAPI1__new_0() int64 {
	GameInputMotionEventProcessorAPI1__clinit()
	var this int64 = jnew(jcid_GameInputMotionEventProcessorAPI1, jsize_GameInputMotionEventProcessorAPI1)
	_ = this
	GameInputMotionEventProcessorAPI1__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func GameInputMotionEventProcessorAPI1__m_process_1__pO(this int64, p_motionEvent int64) int64 {
	var l_motionEvent int64 = p_motionEvent
	_ = l_motionEvent
	for {
		var l_x int64 = ji(jm_getX_0(l_motionEvent))
		_ = l_x
		if (jexc != 0) {
			break
		}
		var l_y int64 = ji(jm_getY_0(l_motionEvent))
		_ = l_y
		if (jexc != 0) {
			break
		}
		var l_action int64 = jm_getAction_0(l_motionEvent)
		_ = l_action
		if (jexc != 0) {
			break
		}
		if jt(jb((l_action == MotionEvent__sget_ACTION_DOWN()))) {
			jm_processStartMotionEvent_4__hIIUI(GameInputMotionEventProcessorAPI1__uget_motionRecognizer(this), l_x, l_y, jm_getDeviceId_0(l_motionEvent), 0)
			if (jexc != 0) {
				break
			}
		} else if jt(jb((jt(jb((l_action == MotionEvent__sget_ACTION_UP()))) || jt(jb((l_action == MotionEvent__sget_ACTION_CANCEL())))))) {
			jm_processEndMotionEvent_4__hIIUI(GameInputMotionEventProcessorAPI1__uget_motionRecognizer(this), l_x, l_y, jm_getDeviceId_0(l_motionEvent), 0)
			if (jexc != 0) {
				break
			}
		} else if jt(jb((l_action == MotionEvent__sget_ACTION_MOVE()))) {
			jm_processDraggedMotionEvent_4__hIIUI(GameInputMotionEventProcessorAPI1__uget_motionRecognizer(this), l_x, l_y, jm_getDeviceId_0(l_motionEvent), 0)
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
		jm_put_4__hSOSU(GameInputMotionEventProcessorAPI1__uget_logUtil(this), jgetf_EXCEPTION(GameInputMotionEventProcessorAPI1__uget_commonStrings(this)), this, jgetf_PROCESS(GameInputMotionEventProcessorAPI1__uget_commonStrings(this)), l_e)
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

