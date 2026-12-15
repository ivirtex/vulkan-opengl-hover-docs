[**VK_EXT_blend_operation_advanced**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_blend_operation_advanced.html) — device extension

## Description

This extension adds a number of “advanced” blending operations that **can** be used to perform new color blending operations, many of which are more complex than the standard blend modes provided by unextended Vulkan. This extension requires different styles of usage, depending on the level of hardware support and the enabled features:

- If [VkPhysicalDeviceBlendOperationAdvancedFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceBlendOperationAdvancedFeaturesEXT.html)::`advancedBlendCoherentOperations` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), the new blending operations are supported, but a memory dependency **must** separate each advanced blend operation on a given sample. [VK\_ACCESS\_COLOR\_ATTACHMENT\_READ\_NONCOHERENT\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html) is used to synchronize reads using advanced blend operations.
- If [VkPhysicalDeviceBlendOperationAdvancedFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceBlendOperationAdvancedFeaturesEXT.html)::`advancedBlendCoherentOperations` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), advanced blend operations obey primitive order just like basic blend operations.

In unextended Vulkan, the set of blending operations is limited, and **can** be expressed very simply. The [VK\_BLEND\_OP\_MIN](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html) and [VK\_BLEND\_OP\_MAX](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html) blend operations simply compute component-wise minimums or maximums of source and destination color components. The [VK\_BLEND\_OP\_ADD](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html), [VK\_BLEND\_OP\_SUBTRACT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html), and [VK\_BLEND\_OP\_REVERSE\_SUBTRACT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html) modes multiply the source and destination colors by source and destination factors and either add the two products together or subtract one from the other. This limited set of operations supports many common blending operations but precludes the use of more sophisticated transparency and blending operations commonly available in many dedicated imaging APIs.

This extension provides a number of new “advanced” blending operations. Unlike traditional blending operations using [VK\_BLEND\_OP\_ADD](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html), these blending equations do not use source and destination factors specified by [VkBlendFactor](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendFactor.html). Instead, each blend operation specifies a complete equation based on the source and destination colors. These new blend operations are used for both RGB and alpha components; they **must** not be used to perform separate RGB and alpha blending (via different values of color and alpha [VkBlendOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)).

These blending operations are performed using premultiplied colors, where RGB colors **can** be considered premultiplied or non-premultiplied by alpha, according to the `srcPremultiplied` and `dstPremultiplied` members of [VkPipelineColorBlendAdvancedStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendAdvancedStateCreateInfoEXT.html). If a color is considered non-premultiplied, the (R,G,B) color components are multiplied by the alpha component prior to blending. For non-premultiplied color components in the range \[0,1], the corresponding premultiplied color component would have values in the range \[0 × A, 1 × A].

Many of these advanced blending equations are formulated where the result of blending source and destination colors with partial coverage have three separate contributions: from the portions covered by both the source and the destination, from the portion covered only by the source, and from the portion covered only by the destination. The blend parameter [VkPipelineColorBlendAdvancedStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendAdvancedStateCreateInfoEXT.html)::`blendOverlap` **can** be used to specify a correlation between source and destination pixel coverage. If set to [VK\_BLEND\_OVERLAP\_CONJOINT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOverlapEXT.html), the source and destination are considered to have maximal overlap, as would be the case if drawing two objects on top of each other. If set to [VK\_BLEND\_OVERLAP\_DISJOINT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOverlapEXT.html), the source and destination are considered to have minimal overlap, as would be the case when rendering a complex polygon tessellated into individual non-intersecting triangles. If set to [VK\_BLEND\_OVERLAP\_UNCORRELATED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOverlapEXT.html), the source and destination coverage are assumed to have no spatial correlation within the pixel.

In addition to the coherency issues on implementations not supporting `advancedBlendCoherentOperations`, this extension has several limitations worth noting. First, the new blend operations have a limit on the number of color attachments they **can** be used with, as indicated by [VkPhysicalDeviceBlendOperationAdvancedPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceBlendOperationAdvancedPropertiesEXT.html)::`advancedBlendMaxColorAttachments`. Additionally, blending precision **may** be limited to 16-bit floating-point, which **may** result in a loss of precision and dynamic range for framebuffer formats with 32-bit floating-point components, and in a loss of precision for formats with 12- and 16-bit signed or unsigned normalized integer components.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceBlendOperationAdvancedFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceBlendOperationAdvancedFeaturesEXT.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceBlendOperationAdvancedPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceBlendOperationAdvancedPropertiesEXT.html)
- Extending [VkPipelineColorBlendStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendStateCreateInfo.html):

  - [VkPipelineColorBlendAdvancedStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendAdvancedStateCreateInfoEXT.html)

## New Enums

- [VkBlendOverlapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOverlapEXT.html)

## New Enum Constants

- `VK_EXT_BLEND_OPERATION_ADVANCED_EXTENSION_NAME`
- `VK_EXT_BLEND_OPERATION_ADVANCED_SPEC_VERSION`
- Extending [VkAccessFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html):

  - [VK\_ACCESS\_COLOR\_ATTACHMENT\_READ\_NONCOHERENT\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html)
- Extending [VkBlendOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html):

  - [VK\_BLEND\_OP\_BLUE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_COLORBURN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_COLORDODGE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_CONTRAST\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_DARKEN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_DIFFERENCE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_DST\_ATOP\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_DST\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_DST\_IN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_DST\_OUT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_DST\_OVER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_EXCLUSION\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_GREEN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_HARDLIGHT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_HARDMIX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_HSL\_COLOR\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_HSL\_HUE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_HSL\_LUMINOSITY\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_HSL\_SATURATION\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_INVERT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_INVERT\_OVG\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_INVERT\_RGB\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_LIGHTEN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_LINEARBURN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_LINEARDODGE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_LINEARLIGHT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_MINUS\_CLAMPED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_MINUS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_MULTIPLY\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_OVERLAY\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_PINLIGHT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_PLUS\_CLAMPED\_ALPHA\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_PLUS\_CLAMPED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_PLUS\_DARKER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_PLUS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_RED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_SCREEN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_SOFTLIGHT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_SRC\_ATOP\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_SRC\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_SRC\_IN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_SRC\_OUT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_SRC\_OVER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_VIVIDLIGHT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_XOR\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
  - [VK\_BLEND\_OP\_ZERO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlendOp.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_BLEND\_OPERATION\_ADVANCED\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_BLEND\_OPERATION\_ADVANCED\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_COLOR\_BLEND\_ADVANCED\_STATE\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
