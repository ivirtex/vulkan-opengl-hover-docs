[**VK_KHR_driver_properties**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_driver_properties.html) — device extension

## Description

This extension provides a new physical device query which allows retrieving information about the driver implementation, allowing applications to determine which physical device corresponds to which particular vendor’s driver, and which conformance test suite version the driver implementation is compliant with.

## Promotion to Vulkan 1.2

All functionality in this extension is included in core Vulkan 1.2, with the KHR suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.

## New Structures

- [VkConformanceVersionKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkConformanceVersionKHR.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceDriverPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDriverPropertiesKHR.html)

## New Enums

- [VkDriverIdKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDriverIdKHR.html)

## New Enum Constants

- `VK_KHR_DRIVER_PROPERTIES_EXTENSION_NAME`
- `VK_KHR_DRIVER_PROPERTIES_SPEC_VERSION`
- [VK\_MAX\_DRIVER\_INFO\_SIZE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_DRIVER_INFO_SIZE_KHR.html)
- [VK\_MAX\_DRIVER\_NAME\_SIZE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_DRIVER_NAME_SIZE_KHR.html)
- Extending [VkDriverId](https://docs.vulkan.org/refpages/latest/refpages/source/VkDriverId.html):

  - [VK\_DRIVER\_ID\_AMD\_OPEN\_SOURCE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDriverIdKHR.html)
  - [VK\_DRIVER\_ID\_AMD\_PROPRIETARY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDriverIdKHR.html)
  - [VK\_DRIVER\_ID\_ARM\_PROPRIETARY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDriverIdKHR.html)
  - [VK\_DRIVER\_ID\_BROADCOM\_PROPRIETARY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDriverIdKHR.html)
  - [VK\_DRIVER\_ID\_GGP\_PROPRIETARY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDriverIdKHR.html)
  - [VK\_DRIVER\_ID\_GOOGLE\_SWIFTSHADER\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDriverIdKHR.html)
  - [VK\_DRIVER\_ID\_IMAGINATION\_PROPRIETARY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDriverIdKHR.html)
  - [VK\_DRIVER\_ID\_INTEL\_OPEN\_SOURCE\_MESA\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDriverIdKHR.html)
  - [VK\_DRIVER\_ID\_INTEL\_PROPRIETARY\_WINDOWS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDriverIdKHR.html)
  - [VK\_DRIVER\_ID\_MESA\_RADV\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDriverIdKHR.html)
  - [VK\_DRIVER\_ID\_NVIDIA\_PROPRIETARY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDriverIdKHR.html)
  - [VK\_DRIVER\_ID\_QUALCOMM\_PROPRIETARY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDriverIdKHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DRIVER\_PROPERTIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
