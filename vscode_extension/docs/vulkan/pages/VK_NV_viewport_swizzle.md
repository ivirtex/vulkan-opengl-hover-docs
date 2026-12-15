[**VK_NV_viewport_swizzle**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_viewport_swizzle.html) — device extension

## Description

This extension provides a new per-viewport swizzle that can modify the position of primitives sent to each viewport. New viewport swizzle state is added for each viewport, and a new position vector is computed for each vertex by selecting from and optionally negating any of the four components of the original position vector.

This new viewport swizzle is useful for a number of algorithms, including single-pass cube map rendering (broadcasting a primitive to multiple faces and reorienting the vertex position for each face) and voxel rasterization. The per-viewport component remapping and negation provided by the swizzle allows application code to re-orient three-dimensional geometry with a view along any of the **X**, **Y**, or **Z** axes. If a perspective projection and depth buffering is required, 1/W buffering should be used, as described in the single-pass cube map rendering example in the “Issues” section below.

## New Structures

- [VkViewportSwizzleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkViewportSwizzleNV.html)
- Extending [VkPipelineViewportStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportStateCreateInfo.html):

  - [VkPipelineViewportSwizzleStateCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportSwizzleStateCreateInfoNV.html)

## New Enums

- [VkViewportCoordinateSwizzleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkViewportCoordinateSwizzleNV.html)

## New Bitmasks

- [VkPipelineViewportSwizzleStateCreateFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportSwizzleStateCreateFlagsNV.html)

## New Enum Constants

- `VK_NV_VIEWPORT_SWIZZLE_EXTENSION_NAME`
- `VK_NV_VIEWPORT_SWIZZLE_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_VIEWPORT\_SWIZZLE\_STATE\_CREATE\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
