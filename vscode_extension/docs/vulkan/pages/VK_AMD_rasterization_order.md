[**VK_AMD_rasterization_order**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_rasterization_order.html) — device extension

## Description

This extension introduces the possibility for the application to control the order of primitive rasterization. In unextended Vulkan, the following stages are guaranteed to execute in *API order*:

- depth bounds test
- stencil test, stencil op, and stencil write
- depth test and depth write
- occlusion queries
- blending, logic op, and color write

This extension enables applications to opt into a relaxed, implementation defined primitive rasterization order that may allow better parallel processing of primitives and thus enabling higher primitive throughput. It is applicable in cases where the primitive rasterization order is known to not affect the output of the rendering or any differences caused by a different rasterization order are not a concern from the point of view of the application’s purpose.

A few examples of cases when using the relaxed primitive rasterization order would not have an effect on the final rendering:

- If the primitives rendered are known to not overlap in framebuffer space.
- If depth testing is used with a comparison operator of [VK\_COMPARE\_OP\_LESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompareOp.html), [VK\_COMPARE\_OP\_LESS\_OR\_EQUAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompareOp.html), [VK\_COMPARE\_OP\_GREATER](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompareOp.html), or [VK\_COMPARE\_OP\_GREATER\_OR\_EQUAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompareOp.html), and the primitives rendered are known to not overlap in clip space.
- If depth testing is not used and blending is enabled for all attachments with a commutative blend operator.

## New Structures

- Extending [VkPipelineRasterizationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateCreateInfo.html):

  - [VkPipelineRasterizationStateRasterizationOrderAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateRasterizationOrderAMD.html)

## New Enums

- [VkRasterizationOrderAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkRasterizationOrderAMD.html)

## New Enum Constants

- `VK_AMD_RASTERIZATION_ORDER_EXTENSION_NAME`
- `VK_AMD_RASTERIZATION_ORDER_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_RASTERIZATION\_STATE\_RASTERIZATION\_ORDER\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Examples

None

## Issues

None
