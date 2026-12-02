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
// jpackage org.allbinary.logic.communication.smtp.queue
// jclass BasicEmailQueue extends BasicQueue implements EmailQueueInterface
// jfield BasicEmailQueue logUtil
var BasicEmailQueue__sinit int64 = 0
var BasicEmailQueue__sv_instance int64 = 0
func BasicEmailQueue__sget_instance() int64 {
	BasicEmailQueue__clinit()
	return BasicEmailQueue__sv_instance
	return 0
}
func BasicEmailQueue__sset_instance(v int64) int64 {
	BasicEmailQueue__clinit()
	BasicEmailQueue__sv_instance = v
	return v
	return 0
}
var BasicEmailQueue__sv_basicEmailQueue int64 = 0
func BasicEmailQueue__sget_basicEmailQueue() int64 {
	BasicEmailQueue__clinit()
	return BasicEmailQueue__sv_basicEmailQueue
	return 0
}
func BasicEmailQueue__sset_basicEmailQueue(v int64) int64 {
	BasicEmailQueue__clinit()
	BasicEmailQueue__sv_basicEmailQueue = v
	return v
	return 0
}
func BasicEmailQueue__clinit() int64 {
	if (BasicEmailQueue__sinit != 0) {
		return 0
	}
	BasicEmailQueue__sinit = 1
	BasicQueue__clinit()
	BasicEmailQueue__sv_instance = BasicEmailQueue__new_0()
	return 0
	return 0
}
func BasicEmailQueue__initFields(this int64) int64 {
	BasicEmailQueue__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicEmailQueue__init_0(this int64) int64 {
	BasicQueue__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicEmailQueue__initFields(this)
	return 0
	return 0
}
func BasicEmailQueue__new_0() int64 {
	BasicEmailQueue__clinit()
	var this int64 = jnew(jcid_BasicEmailQueue, jsize_BasicEmailQueue)
	_ = this
	BasicEmailQueue__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func BasicEmailQueue__s_getInstance_0() int64 {
	BasicEmailQueue__clinit()
	if jt(jb((BasicEmailQueue__sget_basicEmailQueue() == 0))) {
		BasicEmailQueue__sset_basicEmailQueue(BasicEmailQueue__new_0())
		if (jexc != 0) {
			return 0
		}
	}
	return BasicEmailQueue__sget_basicEmailQueue()
	return 0
	return 0
}
func BasicEmailQueue__m_offer_1__pO(this int64, p_emailInterface int64) int64 {
	var l_emailInterface int64 = p_emailInterface
	_ = l_emailInterface
	jm_offer_1__hO(this, l_emailInterface)
	if (jexc != 0) {
		return 0
	}
	jm_post_1__hO(this, l_emailInterface)
	if (jexc != 0) {
		return 0
	}
	return 1
	return 0
	return 0
}
func BasicEmailQueue__m_remove_1__pO(this int64, p_emailInterface int64) int64 {
	var l_emailInterface int64 = p_emailInterface
	_ = l_emailInterface
	jm_remove_1__hO(this, l_emailInterface)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicEmailQueue__m_remove_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func BasicEmailQueue__m_post_1__pO(this int64, p_emailInterface int64) int64 {
	var l_emailInterface int64 = p_emailInterface
	_ = l_emailInterface
	if jt(jm_send_1__hO(this, l_emailInterface)) {
		jm_remove_1__hO(this, l_emailInterface)
		if (jexc != 0) {
			return 0
		}
		jm_processAllUnsent_0(this)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func BasicEmailQueue__m_processAllUnsent_0(this int64) int64 {
	var l_size int64 = jm_size_0(BasicEmailQueue__uget_queueVector(this))
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N69105 bool = true
		_ = jfirst_N69105
		for {
			if (!jfirst_N69105) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69105 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_emailInterface int64 = jm_get_1__hI(BasicEmailQueue__uget_queueVector(this), l_index)
			_ = l_emailInterface
			if (jexc != 0) {
				break
			}
			if jt(jm_send_1__hO(this, l_emailInterface)) {
				jm_remove_1__hO(this, l_emailInterface)
				if (jexc != 0) {
					break
				}
				jm_processAllUnsent_0(this)
				if (jexc != 0) {
					break
				}
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicEmailQueue__m_send_1__pO(this int64, p_emailInterface int64) int64 {
	var l_emailInterface int64 = p_emailInterface
	_ = l_emailInterface
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(BasicEmailQueue__uget_logUtil(this), jr_concat(jr_literal(&jls_3c9c0ca1ebf4, "Sending: "), jm_log_0(l_emailInterface)), this, jr_literal(&jls_49215f2d42b2, "send"))
			if (jexc != 0) {
				break
			}
		}
		Transport__s_send_1__hU(jm_getMimeMessage_0(l_emailInterface))
		if (jexc != 0) {
			break
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_putF_3__hSOS(BasicEmailQueue__uget_logUtil(this), jr_concat(jr_literal(&jls_e5df049edb7f, "Email Send Debug: "), jm_getDebugInfo_0(l_emailInterface)), this, jr_literal(&jls_49215f2d42b2, "send"))
			if (jexc != 0) {
				break
			}
		}
		return 1
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_EMAILLOGGING(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(BasicEmailQueue__uget_logUtil(this), jr_concat(jr_literal(&jls_5e5e9d82f06b, "Failed Email Send Debug: "), jm_getDebugInfo_0(l_emailInterface)), this, jr_literal(&jls_49215f2d42b2, "send"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_3c9c0ca1ebf4 int64 = 0
var jls_49215f2d42b2 int64 = 0
var jls_e5df049edb7f int64 = 0
var jls_5e5e9d82f06b int64 = 0

