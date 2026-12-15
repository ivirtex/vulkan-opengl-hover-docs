[**VK_KHR_maintenance8**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance8.html) — device extension

## Description

[VK\_KHR\_maintenance8](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance8.html) adds a collection of minor features, none of which would warrant an entire extension of their own.

The new features are as follows:

- Allow copies between depth/stencil and “matching” color attachments
- Allow `dstCache` in `vkMergePipelineCaches` to be implicitly synchronized.
- Require src/dst sync scopes to work when doing queue family ownership transfers
- Support `Offset` (as an alternative to `ConstOffset`) image operand in texture sampling and fetch operations
- Use the SPIR-V definition of `OpSRem` and `OpSMod`, making these operations produce well-defined results for negative operands
- Loosen layer restrictions when blitting from 3D images to other image types
- Add space for an additional 64 access flags for use with VkMemoryBarrier2, VkBufferMemoryBarrier2, and VkImageMemoryBarrier2

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceMaintenance8FeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance8FeaturesKHR.html)
- Extending [VkSubpassDependency2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDependency2.html), [VkBufferMemoryBarrier2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferMemoryBarrier2.html), [VkImageMemoryBarrier2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageMemoryBarrier2.html), [VkMemoryBarrier2](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryBarrier2.html), [VkMemoryRangeBarrierKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRangeBarrierKHR.html):

  - [VkMemoryBarrierAccessFlags3KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryBarrierAccessFlags3KHR.html)

## New Enums

- [VkAccessFlagBits3KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits3KHR.html)
- [VkPipelineCacheCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheCreateFlagBits.html)

## New Bitmasks

- [VkAccessFlags3KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlags3KHR.html)

## New Enum Constants

- `VK_KHR_MAINTENANCE_8_EXTENSION_NAME`
- `VK_KHR_MAINTENANCE_8_SPEC_VERSION`
- Extending [VkDependencyFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyFlagBits.html):

  - [VK\_DEPENDENCY\_QUEUE\_FAMILY\_OWNERSHIP\_TRANSFER\_USE\_ALL\_STAGES\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyFlagBits.html)
- Extending [VkPipelineCacheCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheCreateFlagBits.html):

  - [VK\_PIPELINE\_CACHE\_CREATE\_INTERNALLY\_SYNCHRONIZED\_MERGE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_MEMORY\_BARRIER\_ACCESS\_FLAGS\_3\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MAINTENANCE\_8\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
