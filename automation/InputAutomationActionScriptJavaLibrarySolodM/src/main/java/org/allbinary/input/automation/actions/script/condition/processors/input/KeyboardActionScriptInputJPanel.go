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
// jpackage org.allbinary.input.automation.actions.script.condition.processors.input
// jclass KeyboardActionScriptInputJPanel extends JPanel
// jfield KeyboardActionScriptInputJPanel logUtil commonStrings keyActionScriptInputInterface addKeyJLabel delayBetweenJLabel delayJTextField holdTimeJLabel inputAutomationTypeJComboBox inputTypeJLabel jLabel1 jPanel1 keyActionJButton keyActionJDialog keyIntegerJComboBox keyNameJComboBox normalJRadioButton okJButton pressJRadioButton releaseJRadioButton sequenceJRadioButton simultaneousJRadioButton testJLabel textJTextField timeJTextField titleJLabel
var KeyboardActionScriptInputJPanel__sinit int64 = 0
func KeyboardActionScriptInputJPanel__clinit() int64 {
	if (KeyboardActionScriptInputJPanel__sinit != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__sinit = 1
	JPanel__clinit()
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel__initFields(this int64) int64 {
	KeyboardActionScriptInputJPanel__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel__init_1(this int64, p_keyActionScriptInputInterface int64) int64 {
	var l_keyActionScriptInputInterface int64 = p_keyActionScriptInputInterface
	_ = l_keyActionScriptInputInterface
	JPanel__init_0(this)
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__initFields(this)
	jm_putF_3__hSOS(KeyboardActionScriptInputJPanel__uget_logUtil(this), jgetf_START(KeyboardActionScriptInputJPanel__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(KeyboardActionScriptInputJPanel__uget_commonStrings(this)))
	if (jexc != 0) {
		return 0
	}
	jm_initComponents_0(this)
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_keyActionScriptInputInterface(this, l_keyActionScriptInputInterface)
	var l_defaultComboBoxModel int64 = DefaultComboBoxModel__new_0()
	_ = l_defaultComboBoxModel
	if (jexc != 0) {
		return 0
	}
	jm_addElement_1__hS(l_defaultComboBoxModel, TempInputRobotNames__sget_DX_NAME())
	if (jexc != 0) {
		return 0
	}
	jm_addElement_1__hS(l_defaultComboBoxModel, InputRobot__sget_NAME())
	if (jexc != 0) {
		return 0
	}
	jm_setModel_1__hO(KeyboardActionScriptInputJPanel__uget_inputAutomationTypeJComboBox(this), l_defaultComboBoxModel)
	if (jexc != 0) {
		return 0
	}
	jm_setModel_1__hU(KeyboardActionScriptInputJPanel__uget_keyNameJComboBox(this), KeyNameDefaultComboBoxModelFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	jm_setModel_1__hU(KeyboardActionScriptInputJPanel__uget_keyIntegerJComboBox(this), KeyCharDefaultComboBoxModelFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isNormal_0(KeyboardActionScriptInputJPanel__uget_keyActionScriptInputInterface(this))) {
		jm_setSelected_1__hZ(KeyboardActionScriptInputJPanel__uget_normalJRadioButton(this), 1)
		if (jexc != 0) {
			return 0
		}
		jm_setSelected_1__hZ(KeyboardActionScriptInputJPanel__uget_pressJRadioButton(this), 0)
		if (jexc != 0) {
			return 0
		}
		jm_setSelected_1__hZ(KeyboardActionScriptInputJPanel__uget_releaseJRadioButton(this), 0)
		if (jexc != 0) {
			return 0
		}
	} else if jt(jm_isPress_0(KeyboardActionScriptInputJPanel__uget_keyActionScriptInputInterface(this))) {
		jm_setSelected_1__hZ(KeyboardActionScriptInputJPanel__uget_normalJRadioButton(this), 0)
		if (jexc != 0) {
			return 0
		}
		jm_setSelected_1__hZ(KeyboardActionScriptInputJPanel__uget_pressJRadioButton(this), 1)
		if (jexc != 0) {
			return 0
		}
		jm_setSelected_1__hZ(KeyboardActionScriptInputJPanel__uget_releaseJRadioButton(this), 0)
		if (jexc != 0) {
			return 0
		}
	} else if jt(jm_isRelease_0(KeyboardActionScriptInputJPanel__uget_keyActionScriptInputInterface(this))) {
		jm_setSelected_1__hZ(KeyboardActionScriptInputJPanel__uget_normalJRadioButton(this), 0)
		if (jexc != 0) {
			return 0
		}
		jm_setSelected_1__hZ(KeyboardActionScriptInputJPanel__uget_pressJRadioButton(this), 0)
		if (jexc != 0) {
			return 0
		}
		jm_setSelected_1__hZ(KeyboardActionScriptInputJPanel__uget_releaseJRadioButton(this), 1)
		if (jexc != 0) {
			return 0
		}
	}
	jm_set_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel__new_1(p_keyActionScriptInputInterface int64) int64 {
	KeyboardActionScriptInputJPanel__clinit()
	var this int64 = jnew(jcid_KeyboardActionScriptInputJPanel, jsize_KeyboardActionScriptInputJPanel)
	_ = this
	KeyboardActionScriptInputJPanel__init_1(this, p_keyActionScriptInputInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func KeyboardActionScriptInputJPanel__m_set_0(this int64) int64 {
	var l_inputTypeComboBoxModel int64 = jm_getModel_0(KeyboardActionScriptInputJPanel__uget_inputAutomationTypeJComboBox(this))
	_ = l_inputTypeComboBoxModel
	if (jexc != 0) {
		return 0
	}
	jm_setSelectedItem_1__hS(l_inputTypeComboBoxModel, jm_getName_0(jm_getInputRobotInterface_0(KeyboardActionScriptInputJPanel__uget_keyActionScriptInputInterface(this))))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_textJTextField(this), jm_getText_0(KeyboardActionScriptInputJPanel__uget_keyActionScriptInputInterface(this)))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_delayJTextField(this), jr_strOfLong(jm_getDelayBetweenKeys_0(KeyboardActionScriptInputJPanel__uget_keyActionScriptInputInterface(this))))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_timeJTextField(this), jr_strOfLong(jm_getTime_0(KeyboardActionScriptInputJPanel__uget_keyActionScriptInputInterface(this))))
	if (jexc != 0) {
		return 0
	}
	jm_log_0(KeyboardActionScriptInputJPanel__uget_keyActionScriptInputInterface(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel__m_updateInputType_0(this int64) int64 {
	var l_comboBoxModel int64 = jm_getModel_0(KeyboardActionScriptInputJPanel__uget_inputAutomationTypeJComboBox(this))
	_ = l_comboBoxModel
	if (jexc != 0) {
		return 0
	}
	var l_selectedItem int64 = jm_getSelectedItem_0(l_comboBoxModel)
	_ = l_selectedItem
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), l_selectedItem))) {
		jm_setInputRobotInterface_1__hU(KeyboardActionScriptInputJPanel__uget_keyActionScriptInputInterface(this), jm_get_1__hS(InputRobotFactory__s_getInstance_0(), l_selectedItem))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel__m_getSelectedKey_0(this int64) int64 {
	var l_comboBoxModel int64 = jm_getModel_0(KeyboardActionScriptInputJPanel__uget_keyNameJComboBox(this))
	_ = l_comboBoxModel
	if (jexc != 0) {
		return 0
	}
	var l_selectedItem int64 = jm_getSelectedItem_0(l_comboBoxModel)
	_ = l_selectedItem
	if (jexc != 0) {
		return 0
	}
	if jt(jnot(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), l_selectedItem))) {
		return jm_get_1__hS(KeySingletonFactory__s_getHashtable_0(), l_selectedItem)
	}
	return 0
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel__m_updateKeys_0(this int64) int64 {
	var l_text int64 = jm_getText_0(KeyboardActionScriptInputJPanel__uget_textJTextField(this))
	_ = l_text
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_keyActionScriptInputInterface(this), l_text)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel__m_update_0(this int64) int64 {
	jm_updateInputType_0(this)
	if (jexc != 0) {
		return 0
	}
	jm_updateKeys_0(this)
	if (jexc != 0) {
		return 0
	}
	jm_setTime_1__hI(KeyboardActionScriptInputJPanel__uget_keyActionScriptInputInterface(this), jm_intValue_0(Integer__s_valueOfString_1(jm_getText_0(KeyboardActionScriptInputJPanel__uget_timeJTextField(this)))))
	if (jexc != 0) {
		return 0
	}
	jm_log_0(KeyboardActionScriptInputJPanel__uget_keyActionScriptInputInterface(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel__m_getKeyActionJDialog_0(this int64) int64 {
	return KeyboardActionScriptInputJPanel__uget_keyActionJDialog(this)
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel__m_setKeyActionJDialog_1__pO(this int64, p_keyActionJDialog int64) int64 {
	var l_keyActionJDialog int64 = p_keyActionJDialog
	_ = l_keyActionJDialog
	KeyboardActionScriptInputJPanel__uset_keyActionJDialog(this, l_keyActionJDialog)
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel__m_initComponents_0(this int64) int64 {
	KeyboardActionScriptInputJPanel__uset_keyActionJDialog(this, JDialog__new_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_titleJLabel(this, JLabel__new_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_addKeyJLabel(this, JLabel__new_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_keyNameJComboBox(this, JComboBox__new_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_timeJTextField(this, JTextField__new_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_holdTimeJLabel(this, JLabel__new_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_inputAutomationTypeJComboBox(this, JComboBox__new_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_inputTypeJLabel(this, JLabel__new_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_delayJTextField(this, JTextField__new_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_delayBetweenJLabel(this, JLabel__new_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_testJLabel(this, JLabel__new_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_textJTextField(this, JTextField__new_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_pressJRadioButton(this, JRadioButton__new_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_releaseJRadioButton(this, JRadioButton__new_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_normalJRadioButton(this, JRadioButton__new_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_simultaneousJRadioButton(this, JRadioButton__new_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_sequenceJRadioButton(this, JRadioButton__new_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_jPanel1(this, JPanel__new_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_okJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_keyIntegerJComboBox(this, JComboBox__new_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_keyActionJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__uset_jLabel1(this, JLabel__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_setMinimumSize_1__hO(KeyboardActionScriptInputJPanel__uget_keyActionJDialog(this), Dimension__new_2(255, 280))
	if (jexc != 0) {
		return 0
	}
	jm_setHorizontalAlignment_1__hU(KeyboardActionScriptInputJPanel__uget_titleJLabel(this), SwingConstants__sget_CENTER())
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_titleJLabel(this), jr_literal(&jls_b1fbb087dec2, "Keyboard Input Options"))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_addKeyJLabel(this), jr_literal(&jls_ac0460d5099e, "Add Key:"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(KeyboardActionScriptInputJPanel__uget_keyNameJComboBox(this), KeyboardActionScriptInputJPanel_1__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_timeJTextField(this), jgetf_ZERO(CommonPhoneStrings__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_holdTimeJLabel(this), jr_literal(&jls_b8ca756e3cbd, "Hold Time (ms):"))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_inputTypeJLabel(this), jr_literal(&jls_c198b21ab5a4, "Input Type:"))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_delayJTextField(this), jgetf_ZERO(CommonPhoneStrings__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_delayBetweenJLabel(this), jr_literal(&jls_be81a4d86ed8, "Delay Between Keys (ms):"))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_testJLabel(this), jr_literal(&jls_53d5a73ed330, "Text:"))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_textJTextField(this), jgetf_ZERO(CommonPhoneStrings__s_getInstance_0()))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_pressJRadioButton(this), jr_literal(&jls_0e0793476911, "Press"))
	if (jexc != 0) {
		return 0
	}
	jm_setBorder_1__hU(KeyboardActionScriptInputJPanel__uget_pressJRadioButton(this), BorderFactory__s_createEmptyBorder_4__hIIII(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_setMargin_1__hO(KeyboardActionScriptInputJPanel__uget_pressJRadioButton(this), Insets__new_4(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(KeyboardActionScriptInputJPanel__uget_pressJRadioButton(this), KeyboardActionScriptInputJPanel_2__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_releaseJRadioButton(this), jr_literal(&jls_fbc7127ac6e8, "Release"))
	if (jexc != 0) {
		return 0
	}
	jm_setBorder_1__hU(KeyboardActionScriptInputJPanel__uget_releaseJRadioButton(this), BorderFactory__s_createEmptyBorder_4__hIIII(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_setMargin_1__hO(KeyboardActionScriptInputJPanel__uget_releaseJRadioButton(this), Insets__new_4(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(KeyboardActionScriptInputJPanel__uget_releaseJRadioButton(this), KeyboardActionScriptInputJPanel_3__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setSelected_1__hZ(KeyboardActionScriptInputJPanel__uget_normalJRadioButton(this), 1)
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_normalJRadioButton(this), jr_literal(&jls_095bdb44663e, "Normal"))
	if (jexc != 0) {
		return 0
	}
	jm_setBorder_1__hU(KeyboardActionScriptInputJPanel__uget_normalJRadioButton(this), BorderFactory__s_createEmptyBorder_4__hIIII(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_setMargin_1__hO(KeyboardActionScriptInputJPanel__uget_normalJRadioButton(this), Insets__new_4(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(KeyboardActionScriptInputJPanel__uget_normalJRadioButton(this), KeyboardActionScriptInputJPanel_4__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setSelected_1__hZ(KeyboardActionScriptInputJPanel__uget_simultaneousJRadioButton(this), 1)
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_simultaneousJRadioButton(this), jr_literal(&jls_aebb5684a10b, "Simultaneous"))
	if (jexc != 0) {
		return 0
	}
	jm_setBorder_1__hU(KeyboardActionScriptInputJPanel__uget_simultaneousJRadioButton(this), BorderFactory__s_createEmptyBorder_4__hIIII(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_setMargin_1__hO(KeyboardActionScriptInputJPanel__uget_simultaneousJRadioButton(this), Insets__new_4(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(KeyboardActionScriptInputJPanel__uget_simultaneousJRadioButton(this), KeyboardActionScriptInputJPanel_5__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_sequenceJRadioButton(this), jr_literal(&jls_95d4cba49c87, "Sequence"))
	if (jexc != 0) {
		return 0
	}
	jm_setBorder_1__hU(KeyboardActionScriptInputJPanel__uget_sequenceJRadioButton(this), BorderFactory__s_createEmptyBorder_4__hIIII(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_setMargin_1__hO(KeyboardActionScriptInputJPanel__uget_sequenceJRadioButton(this), Insets__new_4(0, 0, 0, 0))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(KeyboardActionScriptInputJPanel__uget_sequenceJRadioButton(this), KeyboardActionScriptInputJPanel_6__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_okJButton(this), jr_literal(&jls_5b3abf9c1aa7, "OK"))
	if (jexc != 0) {
		return 0
	}
	jm_setHorizontalTextPosition_1__hU(KeyboardActionScriptInputJPanel__uget_okJButton(this), SwingConstants__sget_CENTER())
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(KeyboardActionScriptInputJPanel__uget_okJButton(this), KeyboardActionScriptInputJPanel_7__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_add_1__hO(KeyboardActionScriptInputJPanel__uget_jPanel1(this), KeyboardActionScriptInputJPanel__uget_okJButton(this))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(KeyboardActionScriptInputJPanel__uget_keyIntegerJComboBox(this), KeyboardActionScriptInputJPanel_8__new_1(this))
	if (jexc != 0) {
		return 0
	}
	var l_keyActionJDialogLayout int64 = GroupLayout__new_1(jm_getContentPane_0(KeyboardActionScriptInputJPanel__uget_keyActionJDialog(this)))
	_ = l_keyActionJDialogLayout
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(jm_getContentPane_0(KeyboardActionScriptInputJPanel__uget_keyActionJDialog(this)), l_keyActionJDialogLayout)
	if (jexc != 0) {
		return 0
	}
	jm_setHorizontalGroup_1__hU(l_keyActionJDialogLayout, jm_addComponent_4__hOUII(jm_addComponent_5__hOUUII(jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_keyActionJDialogLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addContainerGap_0(jm_addGroup_1__hU(jm_addContainerGap_0(jm_createSequentialGroup_0(l_keyActionJDialogLayout)), jm_addGroup_1__hU(jm_addGroup_1__hU(jm_addGroup_2__hUU(jm_addGroup_1__hU(jm_addComponent_4__hOUIU(jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_keyActionJDialogLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addGroup_1__hU(jm_addPreferredGap_1__hU(jm_addGroup_1__hU(jm_createSequentialGroup_0(l_keyActionJDialogLayout), jm_addComponent_4__hOUUI(jm_addComponent_4__hOUUI(jm_createParallelGroup_2__hUZ(l_keyActionJDialogLayout, jgetf_LEADING(GroupLayout__sget_Alignment()), 0), KeyboardActionScriptInputJPanel__uget_addKeyJLabel(this), GroupLayout__sget_DEFAULT_SIZE(), GroupLayout__sget_DEFAULT_SIZE(), Short__sget_MAX_VALUE()), KeyboardActionScriptInputJPanel__uget_inputTypeJLabel(this), GroupLayout__sget_DEFAULT_SIZE(), GroupLayout__sget_DEFAULT_SIZE(), Short__sget_MAX_VALUE())), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), jm_addGroup_1__hU(jm_addComponent_5__hOUUII(jm_addComponent_4__hOIII(jm_createParallelGroup_1__hU(l_keyActionJDialogLayout, jgetf_TRAILING(GroupLayout__sget_Alignment())), KeyboardActionScriptInputJPanel__uget_inputAutomationTypeJComboBox(this), 0, 148, Short__sget_MAX_VALUE()), KeyboardActionScriptInputJPanel__uget_textJTextField(this), jgetf_LEADING(GroupLayout__sget_Alignment()), GroupLayout__sget_DEFAULT_SIZE(), 148, Short__sget_MAX_VALUE()), jm_addComponent_4__hOUIU(jm_addPreferredGap_1__hU(jm_addComponent_4__hOIII(jm_createSequentialGroup_0(l_keyActionJDialogLayout), KeyboardActionScriptInputJPanel__uget_keyNameJComboBox(this), 0, 101, Short__sget_MAX_VALUE()), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), KeyboardActionScriptInputJPanel__uget_keyIntegerJComboBox(this), GroupLayout__sget_PREFERRED_SIZE(), 41, GroupLayout__sget_PREFERRED_SIZE())))), KeyboardActionScriptInputJPanel__uget_testJLabel(this), GroupLayout__sget_PREFERRED_SIZE(), 60, GroupLayout__sget_PREFERRED_SIZE()), jm_addPreferredGap_3__hUIU(jm_addComponent_1__hO(jm_addPreferredGap_1__hU(jm_addComponent_1__hO(jm_addPreferredGap_1__hU(jm_addComponent_1__hO(jm_createSequentialGroup_0(l_keyActionJDialogLayout), KeyboardActionScriptInputJPanel__uget_normalJRadioButton(this)), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), KeyboardActionScriptInputJPanel__uget_pressJRadioButton(this)), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), KeyboardActionScriptInputJPanel__uget_releaseJRadioButton(this)), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement()), 48, GroupLayout__sget_PREFERRED_SIZE())), jgetf_TRAILING(GroupLayout__sget_Alignment()), jm_addComponent_4__hOUII(jm_addGap_3__hIII(jm_addComponent_1__hO(jm_createSequentialGroup_0(l_keyActionJDialogLayout), KeyboardActionScriptInputJPanel__uget_holdTimeJLabel(this)), 22, 22, 22), KeyboardActionScriptInputJPanel__uget_timeJTextField(this), GroupLayout__sget_DEFAULT_SIZE(), 113, Short__sget_MAX_VALUE())), jm_addComponent_4__hOUIU(jm_addPreferredGap_3__hUII(jm_addComponent_1__hO(jm_createSequentialGroup_0(l_keyActionJDialogLayout), KeyboardActionScriptInputJPanel__uget_delayBetweenJLabel(this)), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement()), 15, Short__sget_MAX_VALUE()), KeyboardActionScriptInputJPanel__uget_delayJTextField(this), GroupLayout__sget_PREFERRED_SIZE(), 68, GroupLayout__sget_PREFERRED_SIZE())), jm_addComponent_1__hO(jm_addPreferredGap_1__hU(jm_addComponent_1__hO(jm_createSequentialGroup_0(l_keyActionJDialogLayout), KeyboardActionScriptInputJPanel__uget_simultaneousJRadioButton(this)), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), KeyboardActionScriptInputJPanel__uget_sequenceJRadioButton(this)))))), KeyboardActionScriptInputJPanel__uget_titleJLabel(this), jgetf_TRAILING(GroupLayout__sget_Alignment()), GroupLayout__sget_DEFAULT_SIZE(), 229, Short__sget_MAX_VALUE()), KeyboardActionScriptInputJPanel__uget_jPanel1(this), GroupLayout__sget_DEFAULT_SIZE(), 229, Short__sget_MAX_VALUE()))
	if (jexc != 0) {
		return 0
	}
	jm_setVerticalGroup_1__hU(l_keyActionJDialogLayout, jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_keyActionJDialogLayout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addContainerGap_0(jm_addComponent_4__hOUUU(jm_addPreferredGap_1__hU(jm_addGroup_1__hU(jm_addPreferredGap_1__hU(jm_addGroup_1__hU(jm_addPreferredGap_1__hU(jm_addGroup_1__hU(jm_addPreferredGap_1__hU(jm_addGroup_1__hU(jm_addPreferredGap_1__hU(jm_addGroup_1__hU(jm_addPreferredGap_1__hU(jm_addGroup_1__hU(jm_addPreferredGap_1__hU(jm_addGroup_1__hU(jm_addPreferredGap_1__hU(jm_addComponent_1__hO(jm_createSequentialGroup_0(l_keyActionJDialogLayout), KeyboardActionScriptInputJPanel__uget_titleJLabel(this)), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), jm_addComponent_4__hOUUU(jm_addComponent_1__hO(jm_createParallelGroup_1__hU(l_keyActionJDialogLayout, jgetf_BASELINE(GroupLayout__sget_Alignment())), KeyboardActionScriptInputJPanel__uget_inputTypeJLabel(this)), KeyboardActionScriptInputJPanel__uget_inputAutomationTypeJComboBox(this), GroupLayout__sget_PREFERRED_SIZE(), GroupLayout__sget_DEFAULT_SIZE(), GroupLayout__sget_PREFERRED_SIZE())), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), jm_addComponent_4__hOUUU(jm_addComponent_4__hOUUU(jm_addComponent_1__hO(jm_createParallelGroup_1__hU(l_keyActionJDialogLayout, jgetf_BASELINE(GroupLayout__sget_Alignment())), KeyboardActionScriptInputJPanel__uget_addKeyJLabel(this)), KeyboardActionScriptInputJPanel__uget_keyIntegerJComboBox(this), GroupLayout__sget_PREFERRED_SIZE(), GroupLayout__sget_DEFAULT_SIZE(), GroupLayout__sget_PREFERRED_SIZE()), KeyboardActionScriptInputJPanel__uget_keyNameJComboBox(this), GroupLayout__sget_PREFERRED_SIZE(), GroupLayout__sget_DEFAULT_SIZE(), GroupLayout__sget_PREFERRED_SIZE())), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), jm_addComponent_4__hOUUU(jm_addComponent_1__hO(jm_createParallelGroup_1__hU(l_keyActionJDialogLayout, jgetf_BASELINE(GroupLayout__sget_Alignment())), KeyboardActionScriptInputJPanel__uget_testJLabel(this)), KeyboardActionScriptInputJPanel__uget_textJTextField(this), GroupLayout__sget_PREFERRED_SIZE(), GroupLayout__sget_DEFAULT_SIZE(), GroupLayout__sget_PREFERRED_SIZE())), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), jm_addComponent_1__hO(jm_addComponent_1__hO(jm_addComponent_1__hO(jm_createParallelGroup_1__hU(l_keyActionJDialogLayout, jgetf_BASELINE(GroupLayout__sget_Alignment())), KeyboardActionScriptInputJPanel__uget_pressJRadioButton(this)), KeyboardActionScriptInputJPanel__uget_normalJRadioButton(this)), KeyboardActionScriptInputJPanel__uget_releaseJRadioButton(this))), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), jm_addComponent_4__hOUUU(jm_addComponent_1__hO(jm_createParallelGroup_1__hU(l_keyActionJDialogLayout, jgetf_BASELINE(GroupLayout__sget_Alignment())), KeyboardActionScriptInputJPanel__uget_holdTimeJLabel(this)), KeyboardActionScriptInputJPanel__uget_timeJTextField(this), GroupLayout__sget_PREFERRED_SIZE(), GroupLayout__sget_DEFAULT_SIZE(), GroupLayout__sget_PREFERRED_SIZE())), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), jm_addComponent_4__hOUUU(jm_addComponent_1__hO(jm_createParallelGroup_1__hU(l_keyActionJDialogLayout, jgetf_BASELINE(GroupLayout__sget_Alignment())), KeyboardActionScriptInputJPanel__uget_delayBetweenJLabel(this)), KeyboardActionScriptInputJPanel__uget_delayJTextField(this), GroupLayout__sget_PREFERRED_SIZE(), GroupLayout__sget_DEFAULT_SIZE(), GroupLayout__sget_PREFERRED_SIZE())), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), jm_addComponent_1__hO(jm_addComponent_1__hO(jm_createParallelGroup_1__hU(l_keyActionJDialogLayout, jgetf_BASELINE(GroupLayout__sget_Alignment())), KeyboardActionScriptInputJPanel__uget_simultaneousJRadioButton(this)), KeyboardActionScriptInputJPanel__uget_sequenceJRadioButton(this))), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement())), KeyboardActionScriptInputJPanel__uget_jPanel1(this), GroupLayout__sget_PREFERRED_SIZE(), GroupLayout__sget_DEFAULT_SIZE(), GroupLayout__sget_PREFERRED_SIZE()))))
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel__u_setMinimumSize_1__hO(this, Dimension__new_2(100, 0))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_keyActionJButton(this), jr_literal(&jls_1d25946a96dc, "Edit"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(KeyboardActionScriptInputJPanel__uget_keyActionJButton(this), KeyboardActionScriptInputJPanel_9__new_1(this))
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_jLabel1(this), jr_literal(&jls_3542a5f42872, "Key:"))
	if (jexc != 0) {
		return 0
	}
	var l_layout int64 = GroupLayout__new_1(this)
	_ = l_layout
	if (jexc != 0) {
		return 0
	}
	jm_setLayout_1__hO(this, l_layout)
	if (jexc != 0) {
		return 0
	}
	jm_setHorizontalGroup_1__hU(l_layout, jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_layout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addComponent_1__hO(jm_addPreferredGap_3__hUII(jm_addComponent_1__hO(jm_createSequentialGroup_0(l_layout), KeyboardActionScriptInputJPanel__uget_jLabel1(this)), jgetf_RELATED(LayoutStyle__sget_ComponentPlacement()), 49, Short__sget_MAX_VALUE()), KeyboardActionScriptInputJPanel__uget_keyActionJButton(this))))
	if (jexc != 0) {
		return 0
	}
	jm_setVerticalGroup_1__hU(l_layout, jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_layout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addComponent_1__hO(jm_addComponent_1__hO(jm_createParallelGroup_1__hU(l_layout, jgetf_BASELINE(GroupLayout__sget_Alignment())), KeyboardActionScriptInputJPanel__uget_jLabel1(this)), KeyboardActionScriptInputJPanel__uget_keyActionJButton(this))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel__m_prependText_1__pO(this int64, p_integer int64) int64 {
	var l_integer int64 = p_integer
	_ = l_integer
	if jt(jb((l_integer != 0))) {
		var l_newKey int64 = jr_concat(jr_concat(jr_literal(&jls_ac6fc171197d, "&#"), jm_toString_0(l_integer)), jr_literal(&jls_23b60981aab9, ";"))
		_ = l_newKey
		if (jexc != 0) {
			return 0
		}
		jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_textJTextField(this), jr_concat(l_newKey, jm_getText_0(KeyboardActionScriptInputJPanel__uget_textJTextField(this))))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel__m_keyIntegerJComboBoxActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_getSelectedIndex_0(KeyboardActionScriptInputJPanel__uget_keyIntegerJComboBox(this))
	if (jexc != 0) {
		return 0
	}
	jm_setSelectedIndex_1__hU(KeyboardActionScriptInputJPanel__uget_keyNameJComboBox(this), jm_getSelectedIndex_0(KeyboardActionScriptInputJPanel__uget_keyIntegerJComboBox(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel__m_sequenceJRadioButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	if jt(jm_isSelected_0(KeyboardActionScriptInputJPanel__uget_sequenceJRadioButton(this))) {
		jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_delayJTextField(this), jgetf_ONE(CommonPhoneStrings__s_getInstance_0()))
		if (jexc != 0) {
			return 0
		}
		jm_setSelected_1__hZ(KeyboardActionScriptInputJPanel__uget_simultaneousJRadioButton(this), 0)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel__m_simultaneousJRadioButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	if jt(jm_isSelected_0(KeyboardActionScriptInputJPanel__uget_simultaneousJRadioButton(this))) {
		jm_setText_1__hS(KeyboardActionScriptInputJPanel__uget_delayJTextField(this), jgetf_ZERO(CommonPhoneStrings__s_getInstance_0()))
		if (jexc != 0) {
			return 0
		}
		jm_setSelected_1__hZ(KeyboardActionScriptInputJPanel__uget_sequenceJRadioButton(this), 0)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel__m_keyNameJComboBoxActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	var l_integer int64 = jm_getSelectedKey_0(this)
	_ = l_integer
	if (jexc != 0) {
		return 0
	}
	jm_prependText_1__hO(this, l_integer)
	if (jexc != 0) {
		return 0
	}
	jm_setSelectedIndex_1__hU(KeyboardActionScriptInputJPanel__uget_keyIntegerJComboBox(this), jm_getSelectedIndex_0(KeyboardActionScriptInputJPanel__uget_keyNameJComboBox(this)))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel__m_okJButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	for {
		jm_update_0(this)
		if (jexc != 0) {
			break
		}
		jm_setVisible_1__hZ(jm_getKeyActionJDialog_0(this), 0)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(KeyboardActionScriptInputJPanel__uget_logUtil(this), jgetf_EXCEPTION(KeyboardActionScriptInputJPanel__uget_commonStrings(this)), this, jr_literal(&jls_0a31fde79442, "okButtonActionPerformed"), l_e)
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
func KeyboardActionScriptInputJPanel__m_keyActionJButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_setVisible_1__hZ(jm_getKeyActionJDialog_0(this), 1)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel__m_normalJRadioButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	if jt(jm_isSelected_0(KeyboardActionScriptInputJPanel__uget_normalJRadioButton(this))) {
		jm_setNormal_0(KeyboardActionScriptInputJPanel__uget_keyActionScriptInputInterface(this))
		if (jexc != 0) {
			return 0
		}
		jm_setSelected_1__hZ(KeyboardActionScriptInputJPanel__uget_pressJRadioButton(this), 0)
		if (jexc != 0) {
			return 0
		}
		jm_setSelected_1__hZ(KeyboardActionScriptInputJPanel__uget_releaseJRadioButton(this), 0)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel__m_releaseJRadioButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	if jt(jm_isSelected_0(KeyboardActionScriptInputJPanel__uget_releaseJRadioButton(this))) {
		jm_setRelease_1__hZ(KeyboardActionScriptInputJPanel__uget_keyActionScriptInputInterface(this), 1)
		if (jexc != 0) {
			return 0
		}
		jm_setPress_1__hZ(KeyboardActionScriptInputJPanel__uget_keyActionScriptInputInterface(this), 0)
		if (jexc != 0) {
			return 0
		}
		jm_setSelected_1__hZ(KeyboardActionScriptInputJPanel__uget_pressJRadioButton(this), 0)
		if (jexc != 0) {
			return 0
		}
		jm_setSelected_1__hZ(KeyboardActionScriptInputJPanel__uget_normalJRadioButton(this), 0)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel__m_pressJRadioButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	if jt(jm_isSelected_0(KeyboardActionScriptInputJPanel__uget_pressJRadioButton(this))) {
		jm_setPress_1__hZ(KeyboardActionScriptInputJPanel__uget_keyActionScriptInputInterface(this), 1)
		if (jexc != 0) {
			return 0
		}
		jm_setRelease_1__hZ(KeyboardActionScriptInputJPanel__uget_keyActionScriptInputInterface(this), 0)
		if (jexc != 0) {
			return 0
		}
		jm_setSelected_1__hZ(KeyboardActionScriptInputJPanel__uget_releaseJRadioButton(this), 0)
		if (jexc != 0) {
			return 0
		}
		jm_setSelected_1__hZ(KeyboardActionScriptInputJPanel__uget_normalJRadioButton(this), 0)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
// jclass KeyboardActionScriptInputJPanel_1 extends ActionListener
// jfield KeyboardActionScriptInputJPanel_1 jouter
// jouter KeyboardActionScriptInputJPanel_1 KeyboardActionScriptInputJPanel
func KeyboardActionScriptInputJPanel_1__clinit() int64 {
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel_1__initFields(this int64) int64 {
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel_1__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_KeyboardActionScriptInputJPanel_1, jsize_KeyboardActionScriptInputJPanel_1)
	_ = this
	KeyboardActionScriptInputJPanel_1__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel_1__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func KeyboardActionScriptInputJPanel_1__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	KeyboardActionScriptInputJPanel_1__u_keyNameJComboBoxActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass KeyboardActionScriptInputJPanel_2 extends ActionListener
// jfield KeyboardActionScriptInputJPanel_2 jouter
// jouter KeyboardActionScriptInputJPanel_2 KeyboardActionScriptInputJPanel
func KeyboardActionScriptInputJPanel_2__clinit() int64 {
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel_2__initFields(this int64) int64 {
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel_2__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_KeyboardActionScriptInputJPanel_2, jsize_KeyboardActionScriptInputJPanel_2)
	_ = this
	KeyboardActionScriptInputJPanel_2__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel_2__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func KeyboardActionScriptInputJPanel_2__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	KeyboardActionScriptInputJPanel_2__u_pressJRadioButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass KeyboardActionScriptInputJPanel_3 extends ActionListener
// jfield KeyboardActionScriptInputJPanel_3 jouter
// jouter KeyboardActionScriptInputJPanel_3 KeyboardActionScriptInputJPanel
func KeyboardActionScriptInputJPanel_3__clinit() int64 {
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel_3__initFields(this int64) int64 {
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel_3__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_KeyboardActionScriptInputJPanel_3, jsize_KeyboardActionScriptInputJPanel_3)
	_ = this
	KeyboardActionScriptInputJPanel_3__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel_3__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func KeyboardActionScriptInputJPanel_3__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	KeyboardActionScriptInputJPanel_3__u_releaseJRadioButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass KeyboardActionScriptInputJPanel_4 extends ActionListener
// jfield KeyboardActionScriptInputJPanel_4 jouter
// jouter KeyboardActionScriptInputJPanel_4 KeyboardActionScriptInputJPanel
func KeyboardActionScriptInputJPanel_4__clinit() int64 {
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel_4__initFields(this int64) int64 {
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel_4__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_KeyboardActionScriptInputJPanel_4, jsize_KeyboardActionScriptInputJPanel_4)
	_ = this
	KeyboardActionScriptInputJPanel_4__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel_4__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func KeyboardActionScriptInputJPanel_4__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	KeyboardActionScriptInputJPanel_4__u_normalJRadioButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass KeyboardActionScriptInputJPanel_5 extends ActionListener
// jfield KeyboardActionScriptInputJPanel_5 jouter
// jouter KeyboardActionScriptInputJPanel_5 KeyboardActionScriptInputJPanel
func KeyboardActionScriptInputJPanel_5__clinit() int64 {
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel_5__initFields(this int64) int64 {
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel_5__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_KeyboardActionScriptInputJPanel_5, jsize_KeyboardActionScriptInputJPanel_5)
	_ = this
	KeyboardActionScriptInputJPanel_5__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel_5__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func KeyboardActionScriptInputJPanel_5__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	KeyboardActionScriptInputJPanel_5__u_simultaneousJRadioButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass KeyboardActionScriptInputJPanel_6 extends ActionListener
// jfield KeyboardActionScriptInputJPanel_6 jouter
// jouter KeyboardActionScriptInputJPanel_6 KeyboardActionScriptInputJPanel
func KeyboardActionScriptInputJPanel_6__clinit() int64 {
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel_6__initFields(this int64) int64 {
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel_6__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_KeyboardActionScriptInputJPanel_6, jsize_KeyboardActionScriptInputJPanel_6)
	_ = this
	KeyboardActionScriptInputJPanel_6__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel_6__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func KeyboardActionScriptInputJPanel_6__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	KeyboardActionScriptInputJPanel_6__u_sequenceJRadioButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass KeyboardActionScriptInputJPanel_7 extends ActionListener
// jfield KeyboardActionScriptInputJPanel_7 jouter
// jouter KeyboardActionScriptInputJPanel_7 KeyboardActionScriptInputJPanel
func KeyboardActionScriptInputJPanel_7__clinit() int64 {
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel_7__initFields(this int64) int64 {
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel_7__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_KeyboardActionScriptInputJPanel_7, jsize_KeyboardActionScriptInputJPanel_7)
	_ = this
	KeyboardActionScriptInputJPanel_7__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel_7__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func KeyboardActionScriptInputJPanel_7__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	KeyboardActionScriptInputJPanel_7__u_okJButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass KeyboardActionScriptInputJPanel_8 extends ActionListener
// jfield KeyboardActionScriptInputJPanel_8 jouter
// jouter KeyboardActionScriptInputJPanel_8 KeyboardActionScriptInputJPanel
func KeyboardActionScriptInputJPanel_8__clinit() int64 {
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel_8__initFields(this int64) int64 {
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel_8__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_KeyboardActionScriptInputJPanel_8, jsize_KeyboardActionScriptInputJPanel_8)
	_ = this
	KeyboardActionScriptInputJPanel_8__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel_8__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func KeyboardActionScriptInputJPanel_8__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	KeyboardActionScriptInputJPanel_8__u_keyIntegerJComboBoxActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass KeyboardActionScriptInputJPanel_9 extends ActionListener
// jfield KeyboardActionScriptInputJPanel_9 jouter
// jouter KeyboardActionScriptInputJPanel_9 KeyboardActionScriptInputJPanel
func KeyboardActionScriptInputJPanel_9__clinit() int64 {
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel_9__initFields(this int64) int64 {
	return 0
	return 0
}
func KeyboardActionScriptInputJPanel_9__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_KeyboardActionScriptInputJPanel_9, jsize_KeyboardActionScriptInputJPanel_9)
	_ = this
	KeyboardActionScriptInputJPanel_9__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	KeyboardActionScriptInputJPanel_9__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func KeyboardActionScriptInputJPanel_9__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	KeyboardActionScriptInputJPanel_9__u_keyActionJButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_b1fbb087dec2 int64 = 0
var jls_ac0460d5099e int64 = 0
var jls_b8ca756e3cbd int64 = 0
var jls_c198b21ab5a4 int64 = 0
var jls_be81a4d86ed8 int64 = 0
var jls_53d5a73ed330 int64 = 0
var jls_0e0793476911 int64 = 0
var jls_fbc7127ac6e8 int64 = 0
var jls_095bdb44663e int64 = 0
var jls_aebb5684a10b int64 = 0
var jls_95d4cba49c87 int64 = 0
var jls_5b3abf9c1aa7 int64 = 0
var jls_1d25946a96dc int64 = 0
var jls_3542a5f42872 int64 = 0
var jls_ac6fc171197d int64 = 0
var jls_23b60981aab9 int64 = 0
var jls_0a31fde79442 int64 = 0

