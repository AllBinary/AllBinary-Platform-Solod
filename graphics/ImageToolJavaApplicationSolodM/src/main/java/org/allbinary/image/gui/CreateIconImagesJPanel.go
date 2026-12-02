//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.image.gui
// jclass CreateIconImagesJPanel extends JPanel implements ImageProcessorInputCompositeInterface
// jfield CreateIconImagesJPanel logUtil commonStrings imageProcessorInput aboveJButton
var CreateIconImagesJPanel__sinit int64 = 0
func CreateIconImagesJPanel__clinit() int64 {
	if (CreateIconImagesJPanel__sinit != 0) {
		return 0
	}
	CreateIconImagesJPanel__sinit = 1
	JPanel__clinit()
	return 0
	return 0
}
func CreateIconImagesJPanel__initFields(this int64) int64 {
	CreateIconImagesJPanel__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	CreateIconImagesJPanel__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CreateIconImagesJPanel__init_1(this int64, p_imageProcessorInput int64) int64 {
	var l_imageProcessorInput int64 = p_imageProcessorInput
	_ = l_imageProcessorInput
	JPanel__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CreateIconImagesJPanel__initFields(this)
	CreateIconImagesJPanel__u_initComponents_0(this)
	if (jexc != 0) {
		return 0
	}
	CreateIconImagesJPanel__uset_imageProcessorInput(this, l_imageProcessorInput)
	var l_numberStringArray int64 = jr_newArray(101)
	_ = l_numberStringArray
	if (jexc != 0) {
		return 0
	}
	jr_aset(l_numberStringArray, 0, jr_strOfLong(((-1))))
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 1
		_ = l_index
		var jfirst_N72981 bool = true
		_ = jfirst_N72981
		for {
			if (!jfirst_N72981) {
				l_index = ji((l_index + 1))
			}
			jfirst_N72981 = false
			if (!jt(jb((l_index < 100)))) {
				break
			}
			jr_aset(l_numberStringArray, l_index, jr_strOfLong(l_index))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	var l_araster int64 = jm_getAlphaRaster_0(jr_aget(jm_getBufferedImageArray_0(CreateIconImagesJPanel__uget_imageProcessorInput(this)), 0))
	_ = l_araster
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_araster == 0))) {
		jr_println(jr_literal(&jls_86c511292312, "there is no Alpha channel!!!!!!!!!"))
		if (jexc != 0) {
			return 0
		}
	} else {
		jr_println(jr_literal(&jls_131f171aa768, "Alpha channel found !"))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func CreateIconImagesJPanel__new_1(p_imageProcessorInput int64) int64 {
	CreateIconImagesJPanel__clinit()
	var this int64 = jnew(jcid_CreateIconImagesJPanel, jsize_CreateIconImagesJPanel)
	_ = this
	CreateIconImagesJPanel__init_1(this, p_imageProcessorInput)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CreateIconImagesJPanel__m_process_0(this int64) int64 {
	jm_start_0(CreateIconImagesJPanel_1__new_1(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CreateIconImagesJPanel__m_getImageProcessorInput_0(this int64) int64 {
	return CreateIconImagesJPanel__uget_imageProcessorInput(this)
	return 0
	return 0
}
func CreateIconImagesJPanel__m_setImageProcessorInput_1__pO(this int64, p_imageProcessorInput int64) int64 {
	var l_imageProcessorInput int64 = p_imageProcessorInput
	_ = l_imageProcessorInput
	CreateIconImagesJPanel__uset_imageProcessorInput(this, l_imageProcessorInput)
	return 0
	return 0
}
func CreateIconImagesJPanel__m_initComponents_0(this int64) int64 {
	CreateIconImagesJPanel__uset_aboveJButton(this, JButton__new_0())
	if (jexc != 0) {
		return 0
	}
	jm_setText_1__hS(CreateIconImagesJPanel__uget_aboveJButton(this), jr_literal(&jls_b7b667fea464, "Process"))
	if (jexc != 0) {
		return 0
	}
	jm_addActionListener_1__hO(CreateIconImagesJPanel__uget_aboveJButton(this), CreateIconImagesJPanel_2__new_1(this))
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
	jm_setHorizontalGroup_1__hU(l_layout, jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_layout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addGap_3__hIII(jm_addComponent_1__hO(jm_createSequentialGroup_0(l_layout), CreateIconImagesJPanel__uget_aboveJButton(this)), 0, 335, Short__sget_MAX_VALUE())))
	if (jexc != 0) {
		return 0
	}
	jm_setVerticalGroup_1__hU(l_layout, jm_addGroup_1__hU(jm_createParallelGroup_1__hU(l_layout, jgetf_LEADING(GroupLayout__sget_Alignment())), jm_addContainerGap_2__hII(jm_addComponent_1__hO(jm_addContainerGap_0(jm_createSequentialGroup_0(l_layout)), CreateIconImagesJPanel__uget_aboveJButton(this)), 286, Short__sget_MAX_VALUE())))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func CreateIconImagesJPanel__m_aboveJButtonActionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	jm_process_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass CreateIconImagesJPanel_1 extends Thread
// jfield CreateIconImagesJPanel_1 jouter
// jouter CreateIconImagesJPanel_1 CreateIconImagesJPanel
func CreateIconImagesJPanel_1__clinit() int64 {
	return 0
	return 0
}
func CreateIconImagesJPanel_1__initFields(this int64) int64 {
	return 0
	return 0
}
func CreateIconImagesJPanel_1__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_CreateIconImagesJPanel_1, jsize_CreateIconImagesJPanel_1)
	_ = this
	CreateIconImagesJPanel_1__uset_jouter(this, p_jouter)
	Thread__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CreateIconImagesJPanel_1__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CreateIconImagesJPanel_1__m_run_0(this int64) int64 {
	var l_logUtil int64 = LogUtil__s_getInstance_0()
	_ = l_logUtil
	if (jexc != 0) {
		return 0
	}
	for {
		var l_imageUtil int64 = ImageUtil__s_getInstance_0()
		_ = l_imageUtil
		if (jexc != 0) {
			break
		}
		var l_stringMaker int64 = StringMaker__new_0()
		_ = l_stringMaker
		if (jexc != 0) {
			break
		}
		var l_imageProcessorInput int64 = jm_getImageProcessorInput_0(CreateIconImagesJPanel_1__uget_jouter(this))
		_ = l_imageProcessorInput
		if (jexc != 0) {
			break
		}
		var l_files int64 = jm_getFiles_0(l_imageProcessorInput)
		_ = l_files
		if (jexc != 0) {
			break
		}
		var l_iconWidthList int64 = BasicArrayListD__new_0()
		_ = l_iconWidthList
		if (jexc != 0) {
			break
		}
		var l_iconHeightList int64 = BasicArrayListD__new_0()
		_ = l_iconHeightList
		if (jexc != 0) {
			break
		}
		jm_add_1__hI(l_iconWidthList, 864)
		if (jexc != 0) {
			break
		}
		jm_add_1__hI(l_iconHeightList, 864)
		if (jexc != 0) {
			break
		}
		var l_ANDROID int64 = jr_literal(&jls_b94e511e011f, "android-icon-")
		_ = l_ANDROID
		var l_IOS int64 = jr_literal(&jls_546638861e5e, "ios-icon-")
		_ = l_IOS
		var l_size int64 = jm_size_0(l_iconWidthList)
		_ = l_size
		if (jexc != 0) {
			break
		}
		var l_width int64 = 0
		_ = l_width
		var l_height int64 = 0
		_ = l_height
		{
			var l_index2 int64 = 0
			_ = l_index2
			var jfirst_N73960 bool = true
			_ = jfirst_N73960
			for {
				if (!jfirst_N73960) {
					l_index2 = ji((l_index2 + 1))
				}
				jfirst_N73960 = false
				if (!jt(jb((l_index2 < l_size)))) {
					break
				}
				l_width = jm_intValue_0((jm_get_1__hI(l_iconWidthList, l_index2)))
				if (jexc != 0) {
					break
				}
				l_height = jm_intValue_0((jm_get_1__hI(l_iconHeightList, l_index2)))
				if (jexc != 0) {
					break
				}
				var l_generatedBufferedImageArray int64 = jm_createBufferedImage3_4__hUIIZ(l_imageUtil, jm_getBufferedImageArray_0(l_imageProcessorInput), l_width, l_height, 1)
				_ = l_generatedBufferedImageArray
				if (jexc != 0) {
					break
				}
				var l_imagePersistanceUtil int64 = ImagePersistanceUtil__s_getInstance_0()
				_ = l_imagePersistanceUtil
				if (jexc != 0) {
					break
				}
				{
					var l_index int64 = 0
					_ = l_index
					var jfirst_N74241 bool = true
					_ = jfirst_N74241
					for {
						if (!jfirst_N74241) {
							l_index = ji((l_index + 1))
						}
						jfirst_N74241 = false
						if (!jt(jb((l_index < jr_alen(l_generatedBufferedImageArray))))) {
							break
						}
						var l_filePath int64 = jm_getAbsolutePath_0(jr_aget(l_files, l_index))
						_ = l_filePath
						if (jexc != 0) {
							break
						}
						var l_endIndex int64 = String__m_lastIndexOfChar_1(l_filePath, 92)
						_ = l_endIndex
						if (jexc != 0) {
							break
						}
						var l_path int64 = jm_substring_2__hII(l_filePath, 0, ji((l_endIndex + 1)))
						_ = l_path
						if (jexc != 0) {
							break
						}
						jm_delete_2__hII(l_stringMaker, 0, jm_length_0(l_stringMaker))
						if (jexc != 0) {
							break
						}
						jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hS(l_stringMaker, l_path), l_ANDROID), l_width), jgetf__PNG(CanvasStrings__s_getInstance_0()))
						if (jexc != 0) {
							break
						}
						var l_newFilePath int64 = jm_toString_0(l_stringMaker)
						_ = l_newFilePath
						if (jexc != 0) {
							break
						}
						jm_saveWithBatik_2__hUO(l_imagePersistanceUtil, AbFile__s_createAbFile_1__hS(l_newFilePath), jr_aget(l_generatedBufferedImageArray, l_index))
						if (jexc != 0) {
							break
						}
						jm_delete_2__hII(l_stringMaker, 0, jm_length_0(l_stringMaker))
						if (jexc != 0) {
							break
						}
						jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hS(l_stringMaker, l_path), l_IOS), l_width), jgetf__PNG(CanvasStrings__s_getInstance_0()))
						if (jexc != 0) {
							break
						}
						l_newFilePath = jm_toString_0(l_stringMaker)
						if (jexc != 0) {
							break
						}
						jm_saveWithBatik_2__hUO(l_imagePersistanceUtil, AbFile__s_createAbFile_1__hS(l_newFilePath), jr_aget(l_generatedBufferedImageArray, l_index))
						if (jexc != 0) {
							break
						}
					}
				}
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		jm_repaint_0(jm_getParent_0(CreateIconImagesJPanel_1__uget_jouter(this)))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(l_logUtil, jgetf_EXCEPTION(CreateIconImagesJPanel_1__uget_commonStrings(this)), this, jgetf_RUN(CreateIconImagesJPanel_1__uget_commonStrings(this)), l_e)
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
// jclass CreateIconImagesJPanel_2 extends ActionListener
// jfield CreateIconImagesJPanel_2 jouter
// jouter CreateIconImagesJPanel_2 CreateIconImagesJPanel
func CreateIconImagesJPanel_2__clinit() int64 {
	return 0
	return 0
}
func CreateIconImagesJPanel_2__initFields(this int64) int64 {
	return 0
	return 0
}
func CreateIconImagesJPanel_2__new_1(p_jouter int64) int64 {
	var this int64 = jnew(jcid_CreateIconImagesJPanel_2, jsize_CreateIconImagesJPanel_2)
	_ = this
	CreateIconImagesJPanel_2__uset_jouter(this, p_jouter)
	ActionListener__init_0(this)
	if (jexc != 0) {
		return 0
	}
	CreateIconImagesJPanel_2__initFields(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func CreateIconImagesJPanel_2__m_actionPerformed_1__pO(this int64, p_evt int64) int64 {
	var l_evt int64 = p_evt
	_ = l_evt
	CreateIconImagesJPanel_2__u_aboveJButtonActionPerformed_1__hU(this, l_evt)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_86c511292312 int64 = 0
var jls_131f171aa768 int64 = 0
var jls_b7b667fea464 int64 = 0
var jls_b94e511e011f int64 = 0
var jls_546638861e5e int64 = 0

