[**VK_EXT_present_mode_fifo_latest_ready**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_present_mode_fifo_latest_ready.html) — device extension

## Description

This device extension adds a new present mode, [VK\_PRESENT\_MODE\_FIFO\_LATEST\_READY\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html).

This tear-free present mode behaves much like [VK\_PRESENT\_MODE\_FIFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html), except that each vertical blanking period dequeues consecutive present requests until the latest ready is found to update the current image.

While this seems similar in concept to [VK\_PRESENT\_MODE\_MAILBOX\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html), the fundamental difference is that the processing of the present requests is done during vblank. From the application perspective, this means for example, that in a flip-based model, a single vblank **may** cause multiple swapchain images to be released at once, while [VK\_PRESENT\_MODE\_MAILBOX\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html) **may** continuously be releasing images as new requests become ready.

This additional present mode is useful when using a time-based present API.

## Promotion to `VK_KHR_present_mode_fifo_latest_ready`

All functionality in this extension is included in `VK_KHR_present_mode_fifo_latest_ready`, with the suffix changed to KHR. The original type and enum names are still available as aliases of the KHR names.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDevicePresentModeFifoLatestReadyFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePresentModeFifoLatestReadyFeaturesEXT.html)

## New Enum Constants

- `VK_EXT_PRESENT_MODE_FIFO_LATEST_READY_EXTENSION_NAME`
- `VK_EXT_PRESENT_MODE_FIFO_LATEST_READY_SPEC_VERSION`
- Extending [VkPresentModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html):

  - [VK\_PRESENT\_MODE\_FIFO\_LATEST\_READY\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PRESENT\_MODE\_FIFO\_LATEST\_READY\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
