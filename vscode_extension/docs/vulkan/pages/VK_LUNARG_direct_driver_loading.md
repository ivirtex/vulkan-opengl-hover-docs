[**VK_LUNARG_direct_driver_loading**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_LUNARG_direct_driver_loading.html) — instance extension

## Description

This extension provides a mechanism for applications to add drivers to the implementation. This allows drivers to be included with an application without requiring installation and is capable of being used in any execution environment, such as a process running with elevated privileges.

## New Structures

- [VkDirectDriverLoadingInfoLUNARG](https://docs.vulkan.org/refpages/latest/refpages/source/VkDirectDriverLoadingInfoLUNARG.html)
- Extending [VkInstanceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateInfo.html):

  - [VkDirectDriverLoadingListLUNARG](https://docs.vulkan.org/refpages/latest/refpages/source/VkDirectDriverLoadingListLUNARG.html)

## New Function Pointers

- [PFN\_vkGetInstanceProcAddrLUNARG](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkGetInstanceProcAddrLUNARG.html)

## New Enums

- [VkDirectDriverLoadingModeLUNARG](https://docs.vulkan.org/refpages/latest/refpages/source/VkDirectDriverLoadingModeLUNARG.html)

## New Bitmasks

- [VkDirectDriverLoadingFlagsLUNARG](https://docs.vulkan.org/refpages/latest/refpages/source/VkDirectDriverLoadingFlagsLUNARG.html)

## New Enum Constants

- `VK_LUNARG_DIRECT_DRIVER_LOADING_EXTENSION_NAME`
- `VK_LUNARG_DIRECT_DRIVER_LOADING_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DIRECT\_DRIVER\_LOADING\_INFO\_LUNARG](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DIRECT\_DRIVER\_LOADING\_LIST\_LUNARG](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
