[**VK_KHR_device_group**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_group.html) — device extension

## Description

This extension provides functionality to use a logical device that consists of multiple physical devices, as created with the `VK_KHR_device_group_creation` extension. A device group can allocate memory across the subdevices, bind memory from one subdevice to a resource on another subdevice, record command buffers where some work executes on an arbitrary subset of the subdevices, and potentially present a swapchain image from one or more subdevices.

## Promotion to Vulkan 1.1

The following enums, types, and commands are included as interactions with `VK_KHR_swapchain`:

- [VK\_STRUCTURE\_TYPE\_DEVICE\_GROUP\_PRESENT\_CAPABILITIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- [VK\_STRUCTURE\_TYPE\_IMAGE\_SWAPCHAIN\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- [VK\_STRUCTURE\_TYPE\_BIND\_IMAGE\_MEMORY\_SWAPCHAIN\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- [VK\_STRUCTURE\_TYPE\_ACQUIRE\_NEXT\_IMAGE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- [VK\_STRUCTURE\_TYPE\_DEVICE\_GROUP\_PRESENT\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- [VK\_STRUCTURE\_TYPE\_DEVICE\_GROUP\_SWAPCHAIN\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- [VK\_SWAPCHAIN\_CREATE\_SPLIT\_INSTANCE\_BIND\_REGIONS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html)
- [VkDeviceGroupPresentModeFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupPresentModeFlagBitsKHR.html)
- [VkDeviceGroupPresentCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupPresentCapabilitiesKHR.html)
- [VkImageSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSwapchainCreateInfoKHR.html)
- [VkBindImageMemorySwapchainInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindImageMemorySwapchainInfoKHR.html)
- [VkAcquireNextImageInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAcquireNextImageInfoKHR.html)
- [VkDeviceGroupPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupPresentInfoKHR.html)
- [VkDeviceGroupSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupSwapchainCreateInfoKHR.html)
- [vkGetDeviceGroupPresentCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceGroupPresentCapabilitiesKHR.html)
- [vkGetDeviceGroupSurfacePresentModesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceGroupSurfacePresentModesKHR.html)
- [vkGetPhysicalDevicePresentRectanglesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDevicePresentRectanglesKHR.html)
- [vkAcquireNextImage2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkAcquireNextImage2KHR.html)

If Vulkan 1.1 and `VK_KHR_swapchain` are supported, these are included by `VK_KHR_swapchain`.

The base functionality in this extension is included in core Vulkan 1.1, with the KHR suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.

## New Commands

- [vkCmdDispatchBaseKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchBaseKHR.html)
- [vkCmdSetDeviceMaskKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDeviceMaskKHR.html)
- [vkGetDeviceGroupPeerMemoryFeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceGroupPeerMemoryFeaturesKHR.html)

If [VK\_KHR\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_surface.html) is supported:

- [vkGetDeviceGroupPresentCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceGroupPresentCapabilitiesKHR.html)
- [vkGetDeviceGroupSurfacePresentModesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceGroupSurfacePresentModesKHR.html)
- [vkGetPhysicalDevicePresentRectanglesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDevicePresentRectanglesKHR.html)

If [VK\_KHR\_swapchain](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_swapchain.html) is supported:

- [vkAcquireNextImage2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkAcquireNextImage2KHR.html)

## New Structures

- Extending [VkBindSparseInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindSparseInfo.html):

  - [VkDeviceGroupBindSparseInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupBindSparseInfoKHR.html)
- Extending [VkCommandBufferBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferBeginInfo.html):

  - [VkDeviceGroupCommandBufferBeginInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupCommandBufferBeginInfoKHR.html)
- Extending [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html):

  - [VkMemoryAllocateFlagsInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlagsInfoKHR.html)
- Extending [VkRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html), [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html):

  - [VkDeviceGroupRenderPassBeginInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupRenderPassBeginInfoKHR.html)
- Extending [VkSubmitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitInfo.html):

  - [VkDeviceGroupSubmitInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupSubmitInfoKHR.html)

If [VK\_KHR\_bind\_memory2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_bind_memory2.html) is supported:

- Extending [VkBindBufferMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindBufferMemoryInfo.html):

  - [VkBindBufferMemoryDeviceGroupInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindBufferMemoryDeviceGroupInfoKHR.html)
- Extending [VkBindImageMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindImageMemoryInfo.html):

  - [VkBindImageMemoryDeviceGroupInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindImageMemoryDeviceGroupInfoKHR.html)

If [VK\_KHR\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_surface.html) is supported:

- [VkDeviceGroupPresentCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupPresentCapabilitiesKHR.html)

If [VK\_KHR\_swapchain](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_swapchain.html) is supported:

- [VkAcquireNextImageInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAcquireNextImageInfoKHR.html)
- Extending [VkBindImageMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindImageMemoryInfo.html):

  - [VkBindImageMemorySwapchainInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindImageMemorySwapchainInfoKHR.html)
- Extending [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html):

  - [VkImageSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSwapchainCreateInfoKHR.html)
- Extending [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html):

  - [VkDeviceGroupPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupPresentInfoKHR.html)
- Extending [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html):

  - [VkDeviceGroupSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupSwapchainCreateInfoKHR.html)

## New Enums

- [VkMemoryAllocateFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlagBitsKHR.html)
- [VkPeerMemoryFeatureFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPeerMemoryFeatureFlagBitsKHR.html)

If [VK\_KHR\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_surface.html) is supported:

- [VkDeviceGroupPresentModeFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupPresentModeFlagBitsKHR.html)

## New Bitmasks

- [VkMemoryAllocateFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlagsKHR.html)
- [VkPeerMemoryFeatureFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPeerMemoryFeatureFlagsKHR.html)

If [VK\_KHR\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_surface.html) is supported:

- [VkDeviceGroupPresentModeFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupPresentModeFlagsKHR.html)

## New Enum Constants

- `VK_KHR_DEVICE_GROUP_EXTENSION_NAME`
- `VK_KHR_DEVICE_GROUP_SPEC_VERSION`
- Extending [VkDependencyFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyFlagBits.html):

  - [VK\_DEPENDENCY\_DEVICE\_GROUP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyFlagBits.html)
- Extending [VkMemoryAllocateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlagBits.html):

  - [VK\_MEMORY\_ALLOCATE\_DEVICE\_MASK\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlagBitsKHR.html)
- Extending [VkPeerMemoryFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPeerMemoryFeatureFlagBits.html):

  - [VK\_PEER\_MEMORY\_FEATURE\_COPY\_DST\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPeerMemoryFeatureFlagBitsKHR.html)
  - [VK\_PEER\_MEMORY\_FEATURE\_COPY\_SRC\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPeerMemoryFeatureFlagBitsKHR.html)
  - [VK\_PEER\_MEMORY\_FEATURE\_GENERIC\_DST\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPeerMemoryFeatureFlagBitsKHR.html)
  - [VK\_PEER\_MEMORY\_FEATURE\_GENERIC\_SRC\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPeerMemoryFeatureFlagBitsKHR.html)
- Extending [VkPipelineCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html):

  - [VK\_PIPELINE\_CREATE\_DISPATCH\_BASE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
  - [VK\_PIPELINE\_CREATE\_DISPATCH\_BASE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
  - [VK\_PIPELINE\_CREATE\_VIEW\_INDEX\_FROM\_DEVICE\_INDEX\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DEVICE\_GROUP\_BIND\_SPARSE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_GROUP\_COMMAND\_BUFFER\_BEGIN\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_GROUP\_RENDER\_PASS\_BEGIN\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_GROUP\_SUBMIT\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_ALLOCATE\_FLAGS\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_KHR\_bind\_memory2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_bind_memory2.html) is supported:

- Extending [VkImageCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html):

  - [VK\_IMAGE\_CREATE\_SPLIT\_INSTANCE\_BIND\_REGIONS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_BIND\_BUFFER\_MEMORY\_DEVICE\_GROUP\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_BIND\_IMAGE\_MEMORY\_DEVICE\_GROUP\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_KHR\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_surface.html) is supported:

- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DEVICE\_GROUP\_PRESENT\_CAPABILITIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_KHR\_swapchain](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_swapchain.html) is supported:

- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_ACQUIRE\_NEXT\_IMAGE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_BIND\_IMAGE\_MEMORY\_SWAPCHAIN\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_GROUP\_PRESENT\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_GROUP\_SWAPCHAIN\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_SWAPCHAIN\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkSwapchainCreateFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html):

  - [VK\_SWAPCHAIN\_CREATE\_SPLIT\_INSTANCE\_BIND\_REGIONS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html)

## New Built-in Variables

- [`DeviceIndex`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-deviceindex)

## New SPIR-V Capabilities

- [`DeviceGroup`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-DeviceGroup)
