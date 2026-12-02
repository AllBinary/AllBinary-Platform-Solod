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
// jpackage org.allbinary.input.automation.robot.osgi
// jclass InputAutomationRobotBundleActivator extends Object implements BundleActivator
// jfield InputAutomationRobotBundleActivator logUtil commonStrings inputRobotInterface serviceFactory
var InputAutomationRobotBundleActivator__sinit int64 = 0
func InputAutomationRobotBundleActivator__clinit() int64 {
	if (InputAutomationRobotBundleActivator__sinit != 0) {
		return 0
	}
	InputAutomationRobotBundleActivator__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func InputAutomationRobotBundleActivator__initFields(this int64) int64 {
	InputAutomationRobotBundleActivator__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InputAutomationRobotBundleActivator__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationRobotBundleActivator__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputAutomationRobotBundleActivator__initFields(this)
	jm_init_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationRobotBundleActivator__new_0() int64 {
	InputAutomationRobotBundleActivator__clinit()
	var this int64 = jnew(jcid_InputAutomationRobotBundleActivator, jsize_InputAutomationRobotBundleActivator)
	_ = this
	InputAutomationRobotBundleActivator__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputAutomationRobotBundleActivator__m_init_0(this int64) int64 {
	jthrow(RuntimeException__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationRobotBundleActivator__m_registerAsService_1__pO(this int64, p_bundleContext int64) int64 {
	var l_bundleContext int64 = p_bundleContext
	_ = l_bundleContext
	OSGIActivatorUtil__s_registerAsService_3__hOOS(l_bundleContext, InputAutomationRobotBundleActivator__u_getServiceFactory_0(this), jm_getName_0(jr_literal(&jls_7c714c1fbbe3, "InputAutomationRobotServiceInterface")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationRobotBundleActivator__m_getInputAutomationRobotChangeListener_1__pO(this int64, p_context int64) int64 {
	var l_context int64 = p_context
	_ = l_context
	var l_serviceReference int64 = jm_getServiceReference_1__hS(l_context, jm_getName_0(jr_literal(&jls_fb6074870e6d, "InputAutomationRobotChangeListener")))
	_ = l_serviceReference
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_serviceReference != 0))) {
		var l_inputAutomationRobotChangeListener int64 = jm_getService_1__hO(l_context, l_serviceReference)
		_ = l_inputAutomationRobotChangeListener
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_inputAutomationRobotChangeListener == 0))) {
			jthrow(Exception__new_1(jr_literal(&jls_56e1a45c4dc1, "No Service For ServiceReference")))
			if (jexc != 0) {
				return 0
			}
		}
		return l_inputAutomationRobotChangeListener
	} else {
		jm_putF_3__hSOS(InputAutomationRobotBundleActivator__uget_logUtil(this), jr_concat(jr_literal(&jls_70c95a7fb83c, "No ServiceReference: "), jm_getName_0(jr_literal(&jls_fb6074870e6d, "InputAutomationRobotChangeListener"))), this, jr_literal(&jls_d8bba80276ca, "getInputAutomationRobotChangeListener"))
		if (jexc != 0) {
			return 0
		}
		return 0
	}
	return 0
	return 0
}
func InputAutomationRobotBundleActivator__m_addRobots_1__pO(this int64, p_context int64) int64 {
	var l_context int64 = p_context
	_ = l_context
	for {
		jm_putF_3__hSOS(InputAutomationRobotBundleActivator__uget_logUtil(this), jgetf_START(InputAutomationRobotBundleActivator__uget_commonStrings(this)), this, jr_literal(&jls_65fef1095a3c, "addRobots"))
		if (jexc != 0) {
			break
		}
		var l_inputAutomationRobotChangeListener int64 = jm_getInputAutomationRobotChangeListener_1__hO(this, l_context)
		_ = l_inputAutomationRobotChangeListener
		if (jexc != 0) {
			break
		}
		if jt(jb((l_inputAutomationRobotChangeListener != 0))) {
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N69417 bool = true
				_ = jfirst_N69417
				for {
					if (!jfirst_N69417) {
						l_index = ji((l_index + 1))
					}
					jfirst_N69417 = false
					if (!jt(jb((l_index < jr_alen(jm_getInputRobotInterface_0(this)))))) {
						break
					}
					var l_inputAutomationRobotChangeEvent int64 = InputAutomationRobotUtil__s_getChangeEvent_1__hU(jr_aget(jm_getInputRobotInterface_0(this), l_index))
					_ = l_inputAutomationRobotChangeEvent
					if (jexc != 0) {
						break
					}
					jm_onAdd_1__hO(l_inputAutomationRobotChangeListener, l_inputAutomationRobotChangeEvent)
					if (jexc != 0) {
						break
					}
				}
			}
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
		jm_putF_3__hSOS(InputAutomationRobotBundleActivator__uget_logUtil(this), jgetf_EXCEPTION(InputAutomationRobotBundleActivator__uget_commonStrings(this)), this, jr_literal(&jls_f6ef4c0a1b54, "addModules"))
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
func InputAutomationRobotBundleActivator__m_removeRobots_1__pO(this int64, p_context int64) int64 {
	var l_context int64 = p_context
	_ = l_context
	for {
		jm_putF_3__hSOS(InputAutomationRobotBundleActivator__uget_logUtil(this), jgetf_START(InputAutomationRobotBundleActivator__uget_commonStrings(this)), this, jr_literal(&jls_200c9e230111, "removeRobots"))
		if (jexc != 0) {
			break
		}
		var l_inputAutomationRobotChangeListener int64 = jm_getInputAutomationRobotChangeListener_1__hO(this, l_context)
		_ = l_inputAutomationRobotChangeListener
		if (jexc != 0) {
			break
		}
		if jt(jb((l_inputAutomationRobotChangeListener != 0))) {
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N69869 bool = true
				_ = jfirst_N69869
				for {
					if (!jfirst_N69869) {
						l_index = ji((l_index + 1))
					}
					jfirst_N69869 = false
					if (!jt(jb((l_index < jr_alen(jm_getInputRobotInterface_0(this)))))) {
						break
					}
					var l_inputAutomationRobotChangeEvent int64 = InputAutomationRobotUtil__s_getChangeEvent_1__hU(jr_aget(jm_getInputRobotInterface_0(this), l_index))
					_ = l_inputAutomationRobotChangeEvent
					if (jexc != 0) {
						break
					}
					jm_onRemove_1__hO(l_inputAutomationRobotChangeListener, l_inputAutomationRobotChangeEvent)
					if (jexc != 0) {
						break
					}
				}
			}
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
		jm_putF_3__hSOS(InputAutomationRobotBundleActivator__uget_logUtil(this), jgetf_EXCEPTION(InputAutomationRobotBundleActivator__uget_commonStrings(this)), this, jr_literal(&jls_200c9e230111, "removeRobots"))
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
func InputAutomationRobotBundleActivator__m_start_1__pO(this int64, p_context int64) int64 {
	var l_context int64 = p_context
	_ = l_context
	jm_putF_3__hSOS(InputAutomationRobotBundleActivator__uget_logUtil(this), jgetf_START(InputAutomationRobotBundleActivator__uget_commonStrings(this)), this, jgetf_START(InputAutomationRobotBundleActivator__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_addRobots_1__hO(this, l_context)
	if (jexc != 0) {
		return 0
	}
	jm_registerAsService_1__hO(this, l_context)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationRobotBundleActivator__m_stop_1__pO(this int64, p_context int64) int64 {
	var l_context int64 = p_context
	_ = l_context
	jm_putF_3__hSOS(InputAutomationRobotBundleActivator__uget_logUtil(this), jr_literal(&jls_fdcb3abb537f, "Stop"), this, jgetf_START(InputAutomationRobotBundleActivator__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_removeRobots_1__hO(this, l_context)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationRobotBundleActivator__m_getServiceFactory_0(this int64) int64 {
	return InputAutomationRobotBundleActivator__uget_serviceFactory(this)
	return 0
	return 0
}
func InputAutomationRobotBundleActivator__m_setServiceFactory_1__pO(this int64, p_serviceObject int64) int64 {
	var l_serviceObject int64 = p_serviceObject
	_ = l_serviceObject
	InputAutomationRobotBundleActivator__uset_serviceFactory(this, l_serviceObject)
	return 0
	return 0
}
func InputAutomationRobotBundleActivator__m_getInputRobotInterface_0(this int64) int64 {
	return InputAutomationRobotBundleActivator__uget_inputRobotInterface(this)
	return 0
	return 0
}
func InputAutomationRobotBundleActivator__m_setInputRobotInterface_1__pA(this int64, p_inputRobotInterface int64) int64 {
	var l_inputRobotInterface int64 = p_inputRobotInterface
	_ = l_inputRobotInterface
	InputAutomationRobotBundleActivator__uset_inputRobotInterface(this, l_inputRobotInterface)
	return 0
	return 0
}
var jls_7c714c1fbbe3 int64 = 0
var jls_fb6074870e6d int64 = 0
var jls_56e1a45c4dc1 int64 = 0
var jls_70c95a7fb83c int64 = 0
var jls_d8bba80276ca int64 = 0
var jls_65fef1095a3c int64 = 0
var jls_f6ef4c0a1b54 int64 = 0
var jls_200c9e230111 int64 = 0
var jls_fdcb3abb537f int64 = 0

