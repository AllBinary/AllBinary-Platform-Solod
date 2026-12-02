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
// jpackage org.allbinary.input.automation.module.generic
// jclass CaptureWorkerUtil extends Object
// jfield CaptureWorkerUtil logUtil
var CaptureWorkerUtil__sinit int64 = 0
func CaptureWorkerUtil__clinit() int64 {
	if (CaptureWorkerUtil__sinit != 0) {
		return 0
	}
	CaptureWorkerUtil__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func CaptureWorkerUtil__initFields(this int64) int64 {
	CaptureWorkerUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CaptureWorkerUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CaptureWorkerUtil__initFields(this)
	return 0
	return 0
}
func CaptureWorkerUtil__new_0() int64 {
	CaptureWorkerUtil__clinit()
	var this int64 = jnew(jcid_CaptureWorkerUtil, jsize_CaptureWorkerUtil)
	_ = this
	CaptureWorkerUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CaptureWorkerUtil__s_processProfileActionConditions_2__pOO(p_vector int64, p_frame int64) int64 {
	CaptureWorkerUtil__clinit()
	var l_vector int64 = p_vector
	_ = l_vector
	var l_frame int64 = p_frame
	_ = l_frame
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	jm_putF_3__hSSS(l_logUtil, jgetf_START(l_commonStrings), jr_literal(&jls_4b1c80cb0e7b, "CaptureWorkerUtil"), jr_literal(&jls_e4fb0c80adbb, "processProfileActionConditions"))
	if (jexc != 0) {
		return 0
	}
	var l_size int64 = jm_size_0(l_vector)
	_ = l_size
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N68287 bool = true
		_ = jfirst_N68287
		for {
			if (!jfirst_N68287) {
				l_index = ji((l_index + 1))
			}
			jfirst_N68287 = false
			if (!jt(jb((l_index < l_size)))) {
				break
			}
			var l_profileActionConditionInterface int64 = jm_get_1__hI(l_vector, l_index)
			_ = l_profileActionConditionInterface
			if (jexc != 0) {
				break
			}
			if jt(jm_shouldProcess_1__hO(l_profileActionConditionInterface, l_frame)) {
				jm_process_1__hO(l_profileActionConditionInterface, l_frame)
				if (jexc != 0) {
					break
				}
			} else {
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_4b1c80cb0e7b int64 = 0
var jls_e4fb0c80adbb int64 = 0

