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
// jpackage org.allbinary.input.automation.configuration
// jclass InputAutomationConfigurationFactory extends Object
// jfield InputAutomationConfigurationFactory logUtil inputAutomationConfiguration
var InputAutomationConfigurationFactory__sinit int64 = 0
var InputAutomationConfigurationFactory__sv_instance int64 = 0
func InputAutomationConfigurationFactory__sget_instance() int64 {
	InputAutomationConfigurationFactory__clinit()
	return InputAutomationConfigurationFactory__sv_instance
	return 0
}
func InputAutomationConfigurationFactory__sset_instance(v int64) int64 {
	InputAutomationConfigurationFactory__clinit()
	InputAutomationConfigurationFactory__sv_instance = v
	return v
	return 0
}
func InputAutomationConfigurationFactory__clinit() int64 {
	if (InputAutomationConfigurationFactory__sinit != 0) {
		return 0
	}
	InputAutomationConfigurationFactory__sinit = 1
	Object__clinit()
	InputAutomationConfigurationFactory__sv_instance = InputAutomationConfigurationFactory__new_0()
	return 0
	return 0
}
func InputAutomationConfigurationFactory__initFields(this int64) int64 {
	InputAutomationConfigurationFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	InputAutomationConfigurationFactory__uset_inputAutomationConfiguration(this, 0)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func InputAutomationConfigurationFactory__s_getInstance_0() int64 {
	InputAutomationConfigurationFactory__clinit()
	return InputAutomationConfigurationFactory__sget_instance()
	return 0
	return 0
}
func InputAutomationConfigurationFactory__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	InputAutomationConfigurationFactory__initFields(this)
	return 0
	return 0
}
func InputAutomationConfigurationFactory__new_0() int64 {
	InputAutomationConfigurationFactory__clinit()
	var this int64 = jnew(jcid_InputAutomationConfigurationFactory, jsize_InputAutomationConfigurationFactory)
	_ = this
	InputAutomationConfigurationFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func InputAutomationConfigurationFactory__m_init_1__pO(this int64, p_abeClientInformation int64) int64 {
	var l_abeClientInformation int64 = p_abeClientInformation
	_ = l_abeClientInformation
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
	var l_INPUT_AUTOMATION_CONFIGURATION int64 = jr_literal(&jls_5f7929d01012, "InputAutomationConfiguration")
	_ = l_INPUT_AUTOMATION_CONFIGURATION
	var l_file int64 = InputAutomationConfiguration__s_getFile_0()
	_ = l_file
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isFile_0(l_file)) {
		jm_putF_3__hSSS(l_logUtil, jr_literal(&jls_9b0fcefef511, "LoadingConfiguration"), l_INPUT_AUTOMATION_CONFIGURATION, jgetf_INIT(l_commonStrings))
		if (jexc != 0) {
			return 0
		}
		var l_jaxbContext int64 = JAXBContext__s_newInstance_1__hU(jr_literal(&jls_5f7929d01012, "InputAutomationConfiguration"))
		_ = l_jaxbContext
		if (jexc != 0) {
			return 0
		}
		var l_unmarshaller int64 = jm_createUnmarshaller_0(l_jaxbContext)
		_ = l_unmarshaller
		if (jexc != 0) {
			return 0
		}
		var l_root int64 = jm_unmarshal_2__hOU(l_unmarshaller, StreamSource__new_1(FileInputStream__new_1(l_file)), jr_literal(&jls_5f7929d01012, "InputAutomationConfiguration"))
		_ = l_root
		if (jexc != 0) {
			return 0
		}
		InputAutomationConfigurationFactory__uset_inputAutomationConfiguration(this, jm_getValue_0(l_root))
		if (jexc != 0) {
			return 0
		}
		var l_inputAutomationModuleConfigurationList int64 = jm_getInputAutomationModuleConfigurationList_0(InputAutomationConfigurationFactory__uget_inputAutomationConfiguration(this))
		_ = l_inputAutomationModuleConfigurationList
		if (jexc != 0) {
			return 0
		}
		jm_putF_3__hSSS(l_logUtil, jr_concat(jr_concat(jr_concat(jr_literal(&jls_d55da8c63ba0, "isInstalled: "), jr_strOfBool(jm_isInstalled_0(InputAutomationConfigurationFactory__uget_inputAutomationConfiguration(this)))), jr_literal(&jls_3b389988698d, " inputAutomationModuleConfigurationList: ")), jr_strOf(l_inputAutomationModuleConfigurationList)), l_INPUT_AUTOMATION_CONFIGURATION, jgetf_INIT(l_commonStrings))
		if (jexc != 0) {
			return 0
		}
		if jt(jb((l_inputAutomationModuleConfigurationList != 0))) {
			var l_size int64 = jm_size_0(l_inputAutomationModuleConfigurationList)
			_ = l_size
			if (jexc != 0) {
				return 0
			}
			var l_inputAutomationModuleConfiguration int64 = 0
			_ = l_inputAutomationModuleConfiguration
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N78304 bool = true
				_ = jfirst_N78304
				for {
					if (!jfirst_N78304) {
						l_index = ji((l_index + 1))
					}
					jfirst_N78304 = false
					if (!jt(jb((l_index < l_size)))) {
						break
					}
					l_inputAutomationModuleConfiguration = jm_get_1__hI(l_inputAutomationModuleConfigurationList, l_index)
					if (jexc != 0) {
						break
					}
					jm_init_1__hO(l_inputAutomationModuleConfiguration, l_abeClientInformation)
					if (jexc != 0) {
						break
					}
				}
			}
			if (jexc != 0) {
				return 0
			}
		}
		jm_putF_3__hSSS(l_logUtil, jr_literal(&jls_c9e982002edb, "LoadedConfiguration"), l_INPUT_AUTOMATION_CONFIGURATION, jgetf_INIT(l_commonStrings))
		if (jexc != 0) {
			return 0
		}
	} else {
		jm_putF_3__hSSS(l_logUtil, jr_literal(&jls_ec829735ea8e, "New Configuration"), l_INPUT_AUTOMATION_CONFIGURATION, jgetf_INIT(l_commonStrings))
		if (jexc != 0) {
			return 0
		}
		InputAutomationConfigurationFactory__uset_inputAutomationConfiguration(this, InputAutomationConfiguration__new_0())
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
var jls_5f7929d01012 int64 = 0
var jls_9b0fcefef511 int64 = 0
var jls_d55da8c63ba0 int64 = 0
var jls_3b389988698d int64 = 0
var jls_c9e982002edb int64 = 0
var jls_ec829735ea8e int64 = 0

