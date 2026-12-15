[**VK_ARM_tensor_controls**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensor_controls.html) — device extension

## Description

This extension adds support for a few tensor features supported on Arm hardware.

## New Structures

- Extending [VkFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties2.html):

  - [VkTensorExplicitTilingFormatPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorExplicitTilingFormatPropertiesARM.html)
- Extending [VkTensorCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateInfoARM.html):

  - [VkTensorRollingBackingCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorRollingBackingCreateInfoARM.html)

## New Enum Constants

- `VK_ARM_TENSOR_CONTROLS_EXTENSION_NAME`
- `VK_ARM_TENSOR_CONTROLS_SPEC_VERSION`
- [VK\_MAX\_TENSOR\_CREATE\_INFO\_ROLLING\_BACKING\_WRAP\_COUNT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_TENSOR_CREATE_INFO_ROLLING_BACKING_WRAP_COUNT_ARM.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_TENSOR\_EXPLICIT\_TILING\_FORMAT\_PROPERTIES\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_TENSOR\_ROLLING\_BACKING\_CREATE\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkTensorTilingARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html):

  - [VK\_TENSOR\_TILING\_BLOCK\_U\_INTERLEAVED\_64K\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html)
  - [VK\_TENSOR\_TILING\_BLOCK\_U\_INTERLEAVED\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html)
  - [VK\_TENSOR\_TILING\_BRICK\_16\_WIDE\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html)
  - [VK\_TENSOR\_TILING\_BRICK\_4\_WIDE\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html)
  - [VK\_TENSOR\_TILING\_BRICK\_8\_WIDE\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html)

## New SPIR-V Capabilities

None.
