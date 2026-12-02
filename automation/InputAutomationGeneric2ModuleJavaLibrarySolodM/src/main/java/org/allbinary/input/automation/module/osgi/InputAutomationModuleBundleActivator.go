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
// jpackage org.allbinary.input.automation.module.osgi
// jclass InputAutomationModuleBundleActivator extends Object implements BundleActivator
// jfield InputAutomationModuleBundleActivator logUtil commonStrings inputAutomationModuleInterface serviceFactory
var InputAutomationModuleBundleActivator__sinit int64 = 0
func InputAutomationModuleBundleActivator__clinit() int64 {
	if (InputAutomationModuleBundleActivator__sinit != 0) {
		return 0
	}
	InputAutomationModuleBundleActivator__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func InputAutomationModuleBundleActivator__initFields(this int64) int64 {
	InputAutomationModuleBundleActivator__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InputAutomationModuleBundleActivator__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationModuleBundleActivator__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputAutomationModuleBundleActivator__initFields(this)
	jm_init_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationModuleBundleActivator__new_0() int64 {
	InputAutomationModuleBundleActivator__clinit()
	var this int64 = jnew(jcid_InputAutomationModuleBundleActivator, jsize_InputAutomationModuleBundleActivator)
	_ = this
	InputAutomationModuleBundleActivator__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputAutomationModuleBundleActivator__m_init_0(this int64) int64 {
	jthrow(RuntimeException__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationModuleBundleActivator__m_getInputAutomationConfigurationModuleChangeListener_1__pO(this int64, p_context int64) int64 {
	var l_context int64 = p_context
	_ = l_context
	var l_serviceReference int64 = jm_getServiceReference_1__hS(l_context, jm_getName_0(jr_literal(&jls_cdb2167dbad7, "InputAutomationConfigurationModuleChangeListener")))
	_ = l_serviceReference
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_serviceReference != 0))) {
		var l_inputAutomationConfigurationModuleChangeListener int64 = jm_getService_1__hO(l_context, l_serviceReference)
		_ = l_inputAutomationConfigurationModuleChangeListener
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_inputAutomationConfigurationModuleChangeListener == 0))) {
			jthrow(Exception__new_1(jr_literal(&jls_56e1a45c4dc1, "No Service For ServiceReference")))
			if (jexc != 0) {
				return 0
			}
		}
		return l_inputAutomationConfigurationModuleChangeListener
	} else {
		jm_putF_3__hSOS(InputAutomationModuleBundleActivator__uget_logUtil(this), jr_concat(jr_literal(&jls_70c95a7fb83c, "No ServiceReference: "), jm_getName_0(jr_literal(&jls_cdb2167dbad7, "InputAutomationConfigurationModuleChangeListener"))), this, jr_literal(&jls_f6ef4c0a1b54, "addModules"))
		if (jexc != 0) {
			return 0
		}
		return 0
	}
	return 0
	return 0
}
func InputAutomationModuleBundleActivator__m_addModules_1__pO(this int64, p_context int64) int64 {
	var l_context int64 = p_context
	_ = l_context
	for {
		jm_putF_3__hSOS(InputAutomationModuleBundleActivator__uget_logUtil(this), jgetf_START(InputAutomationModuleBundleActivator__uget_commonStrings(this)), this, jr_literal(&jls_f6ef4c0a1b54, "addModules"))
		if (jexc != 0) {
			break
		}
		var l_inputAutomationConfigurationModuleChangeListener int64 = jm_getInputAutomationConfigurationModuleChangeListener_1__hO(this, l_context)
		_ = l_inputAutomationConfigurationModuleChangeListener
		if (jexc != 0) {
			break
		}
		if jt(jb((l_inputAutomationConfigurationModuleChangeListener != 0))) {
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N68921 bool = true
				_ = jfirst_N68921
				for {
					if (!jfirst_N68921) {
						l_index = ji((l_index + 1))
					}
					jfirst_N68921 = false
					if (!jt(jb((l_index < jr_alen(jm_getInputAutomationModuleInterface_0(this)))))) {
						break
					}
					var l_inputAutomationConfigurationModuleChangeEvent int64 = InputAutomationConfigurationUtil__s_getChangeEvent_1__hU(jr_aget(jm_getInputAutomationModuleInterface_0(this), l_index))
					_ = l_inputAutomationConfigurationModuleChangeEvent
					if (jexc != 0) {
						break
					}
					jm_onAdd_1__hO(l_inputAutomationConfigurationModuleChangeListener, l_inputAutomationConfigurationModuleChangeEvent)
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
		jm_putF_3__hSOS(InputAutomationModuleBundleActivator__uget_logUtil(this), jgetf_EXCEPTION(InputAutomationModuleBundleActivator__uget_commonStrings(this)), this, jr_literal(&jls_f6ef4c0a1b54, "addModules"))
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
func InputAutomationModuleBundleActivator__m_registerAsService_1__pO(this int64, p_bundleContext int64) int64 {
	var l_bundleContext int64 = p_bundleContext
	_ = l_bundleContext
	OSGIActivatorUtil__s_registerAsService_3__hOOS(l_bundleContext, InputAutomationModuleBundleActivator__u_getServiceFactory_0(this), jm_getName_0(jr_literal(&jls_a26ebfa0a236, "InputAutomationModuleServiceInterface")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationModuleBundleActivator__m_removeModules_1__pO(this int64, p_context int64) int64 {
	var l_context int64 = p_context
	_ = l_context
	for {
		jm_putF_3__hSOS(InputAutomationModuleBundleActivator__uget_logUtil(this), jgetf_START(InputAutomationModuleBundleActivator__uget_commonStrings(this)), this, jr_literal(&jls_32f8bbfc583e, "removeModules"))
		if (jexc != 0) {
			break
		}
		var l_inputAutomationConfigurationModuleChangeListener int64 = jm_getInputAutomationConfigurationModuleChangeListener_1__hO(this, l_context)
		_ = l_inputAutomationConfigurationModuleChangeListener
		if (jexc != 0) {
			break
		}
		if jt(jb((l_inputAutomationConfigurationModuleChangeListener != 0))) {
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N69488 bool = true
				_ = jfirst_N69488
				for {
					if (!jfirst_N69488) {
						l_index = ji((l_index + 1))
					}
					jfirst_N69488 = false
					if (!jt(jb((l_index < jr_alen(jm_getInputAutomationModuleInterface_0(this)))))) {
						break
					}
					var l_inputAutomationConfigurationModuleChangeEvent int64 = InputAutomationConfigurationUtil__s_getChangeEvent_1__hU(jr_aget(jm_getInputAutomationModuleInterface_0(this), l_index))
					_ = l_inputAutomationConfigurationModuleChangeEvent
					if (jexc != 0) {
						break
					}
					jm_onRemove_1__hO(l_inputAutomationConfigurationModuleChangeListener, l_inputAutomationConfigurationModuleChangeEvent)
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
		jm_putF_3__hSOS(InputAutomationModuleBundleActivator__uget_logUtil(this), jgetf_EXCEPTION(InputAutomationModuleBundleActivator__uget_commonStrings(this)), this, jr_literal(&jls_32f8bbfc583e, "removeModules"))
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
func InputAutomationModuleBundleActivator__m_start_1__pO(this int64, p_context int64) int64 {
	var l_context int64 = p_context
	_ = l_context
	jm_putF_3__hSOS(InputAutomationModuleBundleActivator__uget_logUtil(this), jgetf_START(InputAutomationModuleBundleActivator__uget_commonStrings(this)), this, jgetf_START(InputAutomationModuleBundleActivator__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_addModules_1__hO(this, l_context)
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
func InputAutomationModuleBundleActivator__m_stop_1__pO(this int64, p_context int64) int64 {
	var l_context int64 = p_context
	_ = l_context
	jm_putF_3__hSOS(InputAutomationModuleBundleActivator__uget_logUtil(this), jgetf_START(InputAutomationModuleBundleActivator__uget_commonStrings(this)), this, jr_literal(&jls_bd87fd30e3ab, "stop"))
	if (jexc != 0) {
		return 0
	}
	jm_removeModules_1__hO(this, l_context)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationModuleBundleActivator__m_getInputAutomationModuleInterface_0(this int64) int64 {
	return InputAutomationModuleBundleActivator__uget_inputAutomationModuleInterface(this)
	return 0
	return 0
}
func InputAutomationModuleBundleActivator__m_setInputAutomationModuleInterface_1__pA(this int64, p_inputAutomationModuleInterface int64) int64 {
	var l_inputAutomationModuleInterface int64 = p_inputAutomationModuleInterface
	_ = l_inputAutomationModuleInterface
	InputAutomationModuleBundleActivator__uset_inputAutomationModuleInterface(this, l_inputAutomationModuleInterface)
	return 0
	return 0
}
func InputAutomationModuleBundleActivator__m_getServiceFactory_0(this int64) int64 {
	return InputAutomationModuleBundleActivator__uget_serviceFactory(this)
	return 0
	return 0
}
func InputAutomationModuleBundleActivator__m_setServiceFactory_1__pO(this int64, p_serviceObject int64) int64 {
	var l_serviceObject int64 = p_serviceObject
	_ = l_serviceObject
	InputAutomationModuleBundleActivator__uset_serviceFactory(this, l_serviceObject)
	return 0
	return 0
}
var jls_cdb2167dbad7 int64 = 0
var jls_56e1a45c4dc1 int64 = 0
var jls_70c95a7fb83c int64 = 0
var jls_f6ef4c0a1b54 int64 = 0
var jls_a26ebfa0a236 int64 = 0
var jls_32f8bbfc583e int64 = 0
var jls_bd87fd30e3ab int64 = 0

