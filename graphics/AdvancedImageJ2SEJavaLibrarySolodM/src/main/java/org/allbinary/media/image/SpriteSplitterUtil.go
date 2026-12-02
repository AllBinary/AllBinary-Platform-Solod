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
// jpackage org.allbinary.media.image
// jclass SpriteSplitterUtil extends Object
// jfield SpriteSplitterUtil logUtil commonSeps commonStrings ANIMATIONS_LABELS DIRECTIONAL_ANIMATIONS HORIZONTAL_ANIMATIONS HORIZONTAL_SPRITE ROW_NAME _ROW
var SpriteSplitterUtil__sinit int64 = 0
var SpriteSplitterUtil__sv_instance int64 = 0
func SpriteSplitterUtil__sget_instance() int64 {
	SpriteSplitterUtil__clinit()
	return SpriteSplitterUtil__sv_instance
	return 0
}
func SpriteSplitterUtil__sset_instance(v int64) int64 {
	SpriteSplitterUtil__clinit()
	SpriteSplitterUtil__sv_instance = v
	return v
	return 0
}
func SpriteSplitterUtil__clinit() int64 {
	if (SpriteSplitterUtil__sinit != 0) {
		return 0
	}
	SpriteSplitterUtil__sinit = 1
	Object__clinit()
	SpriteSplitterUtil__sv_instance = SpriteSplitterUtil__new_0()
	return 0
	return 0
}
func SpriteSplitterUtil__initFields(this int64) int64 {
	SpriteSplitterUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	SpriteSplitterUtil__uset_commonSeps(this, CommonSeps__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	SpriteSplitterUtil__uset_commonStrings(this, CommonStrings__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	SpriteSplitterUtil__uset_ANIMATIONS_LABELS(this, jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(6), 0, jr_literal(&jls_712668cd27dd, "Row Total:")), 1, jr_literal(&jls_db478189794c, "Column Total:")), 2, jr_literal(&jls_db478189794c, "Column Total:")), 3, jr_literal(&jls_712668cd27dd, "Row Total:")), 4, jr_literal(&jls_db478189794c, "Column Total:")), 5, jr_literal(&jls_712668cd27dd, "Row Total:")))
	if (jexc != 0) {
		return 0
	}
	SpriteSplitterUtil__uset_DIRECTIONAL_ANIMATIONS(this, jr_literal(&jls_2607f1db7862, "Directional DLRU"))
	if (jexc != 0) {
		return 0
	}
	SpriteSplitterUtil__uset_HORIZONTAL_ANIMATIONS(this, jr_literal(&jls_5cc76c8a9320, "Horizontal Animations"))
	if (jexc != 0) {
		return 0
	}
	SpriteSplitterUtil__uset_HORIZONTAL_SPRITE(this, jr_literal(&jls_f65231fd6d32, "Horizontal A=R=Y F=C=X"))
	if (jexc != 0) {
		return 0
	}
	SpriteSplitterUtil__uset_ROW_NAME(this, jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(4), 0, jr_literal(&jls_2bd96b8085e1, "idle")), 1, jr_literal(&jls_d1977c8ed813, "walk")), 2, jr_literal(&jls_557872a6a411, "attack")), 3, jr_literal(&jls_d46f4fad0eb7, "defeat")))
	if (jexc != 0) {
		return 0
	}
	SpriteSplitterUtil__uset__ROW(this, jr_literal(&jls_c13a04bc53fd, "_row"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func SpriteSplitterUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return SpriteSplitterUtil__initFields(this)
	return 0
}
func SpriteSplitterUtil__new_0() int64 {
	SpriteSplitterUtil__clinit()
	var this int64 = jnew(jcid_SpriteSplitterUtil, jsize_SpriteSplitterUtil)
	_ = this
	SpriteSplitterUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func SpriteSplitterUtil__s_getInstance_0() int64 {
	SpriteSplitterUtil__clinit()
	return SpriteSplitterUtil__sget_instance()
	return 0
	return 0
}
func SpriteSplitterUtil__m_process_9__pOIIIIIISO(this int64, p_imageProcessorInput int64, p_totalFrames int64, p_totalAnimations int64, p_widthReduction int64, p_heightReduction int64, p_increaseWidth int64, p_increaseHeight int64, p_spriteType int64, p_visitor int64) int64 {
	var l_imageProcessorInput int64 = p_imageProcessorInput
	_ = l_imageProcessorInput
	var l_totalFrames int64 = p_totalFrames
	_ = l_totalFrames
	var l_totalAnimations int64 = p_totalAnimations
	_ = l_totalAnimations
	var l_widthReduction int64 = p_widthReduction
	_ = l_widthReduction
	var l_heightReduction int64 = p_heightReduction
	_ = l_heightReduction
	var l_increaseWidth int64 = p_increaseWidth
	_ = l_increaseWidth
	var l_increaseHeight int64 = p_increaseHeight
	_ = l_increaseHeight
	var l_spriteType int64 = p_spriteType
	_ = l_spriteType
	var l_visitor int64 = p_visitor
	_ = l_visitor
	var l_bufferedImage int64 = 0
	_ = l_bufferedImage
	var l_generatedBufferedImageArray int64 = 0
	_ = l_generatedBufferedImageArray
	var l_bufferedImageArray int64 = jm_getBufferedImageArray_0(l_imageProcessorInput)
	_ = l_bufferedImageArray
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 0
		_ = l_index
		var jfirst_N70170 bool = true
		_ = jfirst_N70170
		for {
			if (!jfirst_N70170) {
				l_index = ji((l_index + 1))
			}
			jfirst_N70170 = false
			if (!jt(jb((l_index < jr_alen(l_bufferedImageArray))))) {
				break
			}
			l_bufferedImage = jr_aget(l_bufferedImageArray, l_index)
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(SpriteSplitterUtil__uget_logUtil(this), l_spriteType, this, jgetf_RUN(SpriteSplitterUtil__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
			if jt(jb((l_spriteType == SpriteSplitterUtil__uget_HORIZONTAL_SPRITE(this)))) {
				var l_cellHeight int64 = jidiv(jm_getHeight_0(l_bufferedImage), l_totalAnimations)
				_ = l_cellHeight
				if (jexc != 0) {
					break
				}
				var l_cellWidth int64 = jidiv(jm_getWidth_0(l_bufferedImage), l_totalFrames)
				_ = l_cellWidth
				if (jexc != 0) {
					break
				}
				var l_columns int64 = l_totalFrames
				_ = l_columns
				var l_rows int64 = l_totalAnimations
				_ = l_rows
				l_generatedBufferedImageArray = jr_newArray2(l_rows, l_columns)
				if (jexc != 0) {
					break
				}
				jm_putF_3__hSOS(SpriteSplitterUtil__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_866ae76423a4, "Processing Individual Cells columns: "), jr_strOfLong(l_columns)), jr_literal(&jls_8213a01fbb1c, " rows: ")), jr_strOfLong(l_rows)), this, jgetf_RUN(SpriteSplitterUtil__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
				jm_putF_3__hSOS(SpriteSplitterUtil__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_6e63e2803402, "Processing Individual Cells cellHeight: "), jr_strOfLong(l_cellHeight)), jr_literal(&jls_27ce89d0da58, " cellWidth: ")), jr_strOfLong(l_cellWidth)), this, jgetf_RUN(SpriteSplitterUtil__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
				var l_imageUtil int64 = ImageUtil__s_getInstance_0()
				_ = l_imageUtil
				if (jexc != 0) {
					break
				}
				var l_nameEnding int64 = 0
				_ = l_nameEnding
				var l_x int64 = 0
				_ = l_x
				var l_y int64 = 0
				_ = l_y
				{
					var l_index2 int64 = 0
					_ = l_index2
					var jfirst_N73134 bool = true
					_ = jfirst_N73134
					for {
						if (!jfirst_N73134) {
							l_index2 = ji((l_index2 + 1))
						}
						jfirst_N73134 = false
						if (!jt(jb((l_index2 < l_rows)))) {
							break
						}
						l_y = ji((l_cellHeight * l_index2))
						{
							var l_index3 int64 = 0
							_ = l_index3
							var jfirst_N73180 bool = true
							_ = jfirst_N73180
							for {
								if (!jfirst_N73180) {
									l_index3 = ji((l_index3 + 1))
								}
								jfirst_N73180 = false
								if (!jt(jb((l_index3 < l_columns)))) {
									break
								}
								l_x = ji((l_cellWidth * l_index3))
								jr_aset(jr_aget(l_generatedBufferedImageArray, l_index2), l_index3, jm_getSubimage_4__hIIII(l_bufferedImage, ji((l_x + l_widthReduction)), ji((l_y + l_heightReduction)), ji((l_cellWidth - (ji((l_widthReduction * 2))))), ji((l_cellHeight - (ji((l_heightReduction * 2)))))))
								if (jexc != 0) {
									break
								}
								if jt(jb((jt(jb((l_increaseWidth != 0))) || jt(jb((l_increaseHeight != 0)))))) {
									jr_aset(jr_aget(l_generatedBufferedImageArray, l_index2), l_index3, jm_createBufferedImageAllowTranslate_5__hUIIZZ(l_imageUtil, jr_aget(jr_aget(l_generatedBufferedImageArray, l_index2), l_index3), ji((l_cellWidth + l_increaseWidth)), ji((l_cellHeight + l_increaseHeight)), 0, 1))
									if (jexc != 0) {
										break
									}
								}
								l_nameEnding = jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(StringMaker__new_0(), l_index2), jgetf_UNDERSCORE(SpriteSplitterUtil__uget_commonSeps(this))), l_index3))
								if (jexc != 0) {
									break
								}
								jm_visit_3__hUSI(l_visitor, jr_aget(jr_aget(l_generatedBufferedImageArray, l_index2), l_index3), l_nameEnding, l_index)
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
				jm_putF_3__hSOS(SpriteSplitterUtil__uget_logUtil(this), jr_literal(&jls_77d8ec6da5fb, "Processing Rows from Cells"), this, jgetf_RUN(SpriteSplitterUtil__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
				var l_imageUnifierProperties int64 = ImageUnifierProperties__new_0()
				_ = l_imageUnifierProperties
				if (jexc != 0) {
					break
				}
				jm_setRows_1__hU(l_imageUnifierProperties, Integer__s_valueOf_1__hI(1))
				if (jexc != 0) {
					break
				}
				jm_setColumns_1__hU(l_imageUnifierProperties, Integer__s_valueOf_1__hI(l_columns))
				if (jexc != 0) {
					break
				}
				var l_imageUnifierCell int64 = ImageUnifierCell__new_2(Integer__s_valueOf_1__hI(ji((l_cellWidth - (ji((2 * l_widthReduction)))))), Integer__s_valueOf_1__hI(ji((l_cellHeight - (ji((2 * l_heightReduction)))))))
				_ = l_imageUnifierCell
				if (jexc != 0) {
					break
				}
				jm_setImageUnifierCell_1__hO(l_imageUnifierProperties, l_imageUnifierCell)
				if (jexc != 0) {
					break
				}
				{
					var l_index2 int64 = 0
					_ = l_index2
					var jfirst_N74276 bool = true
					_ = jfirst_N74276
					for {
						if (!jfirst_N74276) {
							l_index2 = ji((l_index2 + 1))
						}
						jfirst_N74276 = false
						if (!jt(jb((l_index2 < l_rows)))) {
							break
						}
						l_y = ji((l_cellHeight * l_index2))
						var l_tempBufferedImageArray int64 = jr_newArray(l_columns)
						_ = l_tempBufferedImageArray
						if (jexc != 0) {
							break
						}
						{
							var l_index3 int64 = 0
							_ = l_index3
							var jfirst_N74388 bool = true
							_ = jfirst_N74388
							for {
								if (!jfirst_N74388) {
									l_index3 = ji((l_index3 + 1))
								}
								jfirst_N74388 = false
								if (!jt(jb((l_index3 < l_columns)))) {
									break
								}
								jr_aset(l_tempBufferedImageArray, l_index3, jr_aget(jr_aget(l_generatedBufferedImageArray, l_index2), l_index3))
								if (jexc != 0) {
									break
								}
								l_nameEnding = jm_toString_0(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(StringMaker__new_0(), l_index2), jgetf_UNDERSCORE(SpriteSplitterUtil__uget_commonSeps(this))), 1), SpriteSplitterUtil__uget__ROW(this)))
								if (jexc != 0) {
									break
								}
							}
						}
						if (jexc != 0) {
							break
						}
						var l_generatedBufferedImage int64 = jm_getImage_2__hAO(ImageUnifierUtil__s_getInstance_0(), l_tempBufferedImageArray, l_imageUnifierProperties)
						_ = l_generatedBufferedImage
						if (jexc != 0) {
							break
						}
						jm_visit_3__hOSI(l_visitor, l_generatedBufferedImage, l_nameEnding, l_index)
						if (jexc != 0) {
							break
						}
					}
				}
				if (jexc != 0) {
					break
				}
			} else if jt(jb((l_spriteType == SpriteSplitterUtil__uget_HORIZONTAL_ANIMATIONS(this)))) {
			} else if jt(jb((l_spriteType == SpriteSplitterUtil__uget_DIRECTIONAL_ANIMATIONS(this)))) {
				var l_totalFrames2 int64 = 4
				_ = l_totalFrames2
				var l_cellHeight int64 = jidiv(jm_getHeight_0(l_bufferedImage), l_totalFrames2)
				_ = l_cellHeight
				if (jexc != 0) {
					break
				}
				var l_cellWidth int64 = jidiv(jm_getWidth_0(l_bufferedImage), l_totalAnimations)
				_ = l_cellWidth
				if (jexc != 0) {
					break
				}
				var l_columns int64 = l_totalAnimations
				_ = l_columns
				var l_rows int64 = l_totalFrames2
				_ = l_rows
				l_generatedBufferedImageArray = jr_newArray2(l_rows, l_columns)
				if (jexc != 0) {
					break
				}
				jm_putF_3__hSOS(SpriteSplitterUtil__uget_logUtil(this), jr_literal(&jls_1efd5a767d86, "Processing Individual Cells for each Direction"), this, jgetf_RUN(SpriteSplitterUtil__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
				var l_nameEnding int64 = 0
				_ = l_nameEnding
				var l_x int64 = 0
				_ = l_x
				var l_y int64 = 0
				_ = l_y
				{
					var l_index2 int64 = 0
					_ = l_index2
					var jfirst_N70774 bool = true
					_ = jfirst_N70774
					for {
						if (!jfirst_N70774) {
							l_index2 = ji((l_index2 + 1))
						}
						jfirst_N70774 = false
						if (!jt(jb((l_index2 < l_rows)))) {
							break
						}
						l_y = ji((l_cellHeight * l_index2))
						{
							var l_index3 int64 = 0
							_ = l_index3
							var jfirst_N70820 bool = true
							_ = jfirst_N70820
							for {
								if (!jfirst_N70820) {
									l_index3 = ji((l_index3 + 1))
								}
								jfirst_N70820 = false
								if (!jt(jb((l_index3 < l_columns)))) {
									break
								}
								l_x = ji((l_cellWidth * l_index3))
								jr_aset(jr_aget(l_generatedBufferedImageArray, l_index2), l_index3, jm_getSubimage_4__hIIII(l_bufferedImage, ji((l_x + l_widthReduction)), ji((l_y + l_heightReduction)), ji((l_cellWidth - (ji((l_widthReduction * 2))))), ji((l_cellHeight - (ji((l_heightReduction * 2)))))))
								if (jexc != 0) {
									break
								}
								if jt(jb((jt(jb((l_increaseWidth != 0))) || jt(jb((l_increaseHeight != 0)))))) {
									jr_aset(jr_aget(l_generatedBufferedImageArray, l_index2), l_index3, jm_createBufferedImageAllowTranslate_5__hUIIZZ(ImageUtil__s_getInstance_0(), jr_aget(jr_aget(l_generatedBufferedImageArray, l_index2), l_index3), ji((l_cellWidth + l_increaseWidth)), ji((l_cellHeight + l_increaseHeight)), 0, 1))
									if (jexc != 0) {
										break
									}
								}
								l_nameEnding = jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hU(StringMaker__new_0(), jr_aget(jgetf_DIRECTION_NAME(SpriteSplitterUtil__uget_commonStrings(this)), l_index2)), jgetf_UNDERSCORE(SpriteSplitterUtil__uget_commonSeps(this))), l_index3))
								if (jexc != 0) {
									break
								}
								jm_visit_3__hUSI(l_visitor, jr_aget(jr_aget(l_generatedBufferedImageArray, l_index2), l_index3), l_nameEnding, l_index)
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
				var l_imageUnifierProperties int64 = ImageUnifierProperties__new_0()
				_ = l_imageUnifierProperties
				if (jexc != 0) {
					break
				}
				jm_setRows_1__hU(l_imageUnifierProperties, Integer__s_valueOf_1__hI(1))
				if (jexc != 0) {
					break
				}
				jm_setColumns_1__hU(l_imageUnifierProperties, Integer__s_valueOf_1__hI(l_columns))
				if (jexc != 0) {
					break
				}
				var l_imageUnifierCell int64 = ImageUnifierCell__new_2(ji((Integer__s_valueOf_1__hI(ji((l_cellWidth - (ji((2 * l_widthReduction)))))) + l_increaseWidth)), Integer__s_valueOf_1__hI(ji((ji((l_cellHeight - (ji((2 * l_heightReduction))))) + l_increaseHeight))))
				_ = l_imageUnifierCell
				if (jexc != 0) {
					break
				}
				jm_setImageUnifierCell_1__hO(l_imageUnifierProperties, l_imageUnifierCell)
				if (jexc != 0) {
					break
				}
				jm_putF_3__hSOS(SpriteSplitterUtil__uget_logUtil(this), jr_literal(&jls_9d987ec7ed98, "Processing Rows from Cells for each Direction"), this, jgetf_RUN(SpriteSplitterUtil__uget_commonStrings(this)))
				if (jexc != 0) {
					break
				}
				{
					var l_index2 int64 = 0
					_ = l_index2
					var jfirst_N71973 bool = true
					_ = jfirst_N71973
					for {
						if (!jfirst_N71973) {
							l_index2 = ji((l_index2 + 1))
						}
						jfirst_N71973 = false
						if (!jt(jb((l_index2 < l_rows)))) {
							break
						}
						l_y = ji((l_cellHeight * l_index2))
						var l_tempBufferedImageArray int64 = jr_newArray(l_columns)
						_ = l_tempBufferedImageArray
						if (jexc != 0) {
							break
						}
						{
							var l_index3 int64 = 0
							_ = l_index3
							var jfirst_N72085 bool = true
							_ = jfirst_N72085
							for {
								if (!jfirst_N72085) {
									l_index3 = ji((l_index3 + 1))
								}
								jfirst_N72085 = false
								if (!jt(jb((l_index3 < l_columns)))) {
									break
								}
								jr_aset(l_tempBufferedImageArray, l_index3, jr_aget(jr_aget(l_generatedBufferedImageArray, l_index2), l_index3))
								if (jexc != 0) {
									break
								}
								l_nameEnding = jm_toString_0(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hU(StringMaker__new_0(), jr_aget(jgetf_DIRECTION_NAME(SpriteSplitterUtil__uget_commonStrings(this)), l_index2)), jgetf_UNDERSCORE(SpriteSplitterUtil__uget_commonSeps(this))), 1), SpriteSplitterUtil__uget__ROW(this)))
								if (jexc != 0) {
									break
								}
							}
						}
						if (jexc != 0) {
							break
						}
						var l_generatedBufferedImage int64 = jm_getImage_2__hAO(ImageUnifierUtil__s_getInstance_0(), l_tempBufferedImageArray, l_imageUnifierProperties)
						_ = l_generatedBufferedImage
						if (jexc != 0) {
							break
						}
						jm_visit_3__hOSI(l_visitor, l_generatedBufferedImage, l_nameEnding, l_index)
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
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_712668cd27dd int64 = 0
var jls_db478189794c int64 = 0
var jls_2607f1db7862 int64 = 0
var jls_5cc76c8a9320 int64 = 0
var jls_f65231fd6d32 int64 = 0
var jls_2bd96b8085e1 int64 = 0
var jls_d1977c8ed813 int64 = 0
var jls_557872a6a411 int64 = 0
var jls_d46f4fad0eb7 int64 = 0
var jls_c13a04bc53fd int64 = 0
var jls_866ae76423a4 int64 = 0
var jls_8213a01fbb1c int64 = 0
var jls_6e63e2803402 int64 = 0
var jls_27ce89d0da58 int64 = 0
var jls_77d8ec6da5fb int64 = 0
var jls_1efd5a767d86 int64 = 0
var jls_9d987ec7ed98 int64 = 0

