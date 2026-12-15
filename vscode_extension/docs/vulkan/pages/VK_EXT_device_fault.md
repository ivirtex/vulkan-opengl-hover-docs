[**VK_EXT_device_fault**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_fault.html) — device extension

## Description

Device loss can be triggered by a variety of issues, including invalid API usage, implementation errors, or hardware failures.

This extension introduces a new command: [vkGetDeviceFaultInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceFaultInfoEXT.html), which may be called subsequent to a [VK\_ERROR\_DEVICE\_LOST](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) error code having been returned by the implementation. This command allows developers to query for additional information on GPU faults which may have caused device loss, and to generate binary crash dumps, which may be loaded into external tools for further diagnosis.

## New Commands

- [vkGetDeviceFaultInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceFaultInfoEXT.html)

## New Structures

- [VkDeviceFaultAddressInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressInfoEXT.html)
- [VkDeviceFaultCountsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultCountsEXT.html)
- [VkDeviceFaultInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultInfoEXT.html)
- [VkDeviceFaultVendorBinaryHeaderVersionOneEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultVendorBinaryHeaderVersionOneEXT.html)
- [VkDeviceFaultVendorInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultVendorInfoEXT.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceFaultFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFaultFeaturesEXT.html)

## New Enums

- [VkDeviceFaultAddressTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressTypeEXT.html)
- [VkDeviceFaultVendorBinaryHeaderVersionEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultVendorBinaryHeaderVersionEXT.html)

## New Enum Constants

- `VK_EXT_DEVICE_FAULT_EXTENSION_NAME`
- `VK_EXT_DEVICE_FAULT_SPEC_VERSION`
- Extending [VkDeviceFaultAddressTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressTypeKHR.html):

  - [VK\_DEVICE\_FAULT\_ADDRESS\_TYPE\_EXECUTE\_INVALID\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressTypeEXT.html)
  - [VK\_DEVICE\_FAULT\_ADDRESS\_TYPE\_INSTRUCTION\_POINTER\_FAULT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressTypeEXT.html)
  - [VK\_DEVICE\_FAULT\_ADDRESS\_TYPE\_INSTRUCTION\_POINTER\_INVALID\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressTypeEXT.html)
  - [VK\_DEVICE\_FAULT\_ADDRESS\_TYPE\_INSTRUCTION\_POINTER\_UNKNOWN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressTypeEXT.html)
  - [VK\_DEVICE\_FAULT\_ADDRESS\_TYPE\_NONE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressTypeEXT.html)
  - [VK\_DEVICE\_FAULT\_ADDRESS\_TYPE\_READ\_INVALID\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressTypeEXT.html)
  - [VK\_DEVICE\_FAULT\_ADDRESS\_TYPE\_WRITE\_INVALID\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressTypeEXT.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DEVICE\_FAULT\_COUNTS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_FAULT\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_FAULT\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
