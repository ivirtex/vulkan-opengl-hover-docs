[**VK_EXT_queue_family_foreign**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_queue_family_foreign.html) — device extension

## Description

This extension defines a special queue family, [VK\_QUEUE\_FAMILY\_FOREIGN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QUEUE_FAMILY_FOREIGN_EXT.html), which can be used to transfer ownership of resources backed by external memory to foreign, external queues. This is similar to [VK\_QUEUE\_FAMILY\_EXTERNAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QUEUE_FAMILY_EXTERNAL_KHR.html), defined in `VK_KHR_external_memory`. The key differences between the two are:

- The queues represented by [VK\_QUEUE\_FAMILY\_EXTERNAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QUEUE_FAMILY_EXTERNAL_KHR.html) must share the same physical device and the same driver version as the current [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html). [VK\_QUEUE\_FAMILY\_FOREIGN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QUEUE_FAMILY_FOREIGN_EXT.html) has no such restrictions. It can represent devices and drivers from other vendors, and can even represent non-Vulkan-capable devices.
- All resources backed by external memory support [VK\_QUEUE\_FAMILY\_EXTERNAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QUEUE_FAMILY_EXTERNAL_KHR.html). Support for [VK\_QUEUE\_FAMILY\_FOREIGN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QUEUE_FAMILY_FOREIGN_EXT.html) is more restrictive.
- Applications should expect transitions to/from [VK\_QUEUE\_FAMILY\_FOREIGN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QUEUE_FAMILY_FOREIGN_EXT.html) to be more expensive than transitions to/from [VK\_QUEUE\_FAMILY\_EXTERNAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QUEUE_FAMILY_EXTERNAL_KHR.html).

## New Enum Constants

- `VK_EXT_QUEUE_FAMILY_FOREIGN_EXTENSION_NAME`
- `VK_EXT_QUEUE_FAMILY_FOREIGN_SPEC_VERSION`
- [VK\_QUEUE\_FAMILY\_FOREIGN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QUEUE_FAMILY_FOREIGN_EXT.html)
