[**vkQueueEndDebugUtilsLabelEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueueEndDebugUtilsLabelEXT.html) — Close a queue debug label region

A queue debug label region is closed by calling:

```c
// Provided by VK_EXT_debug_utils
void vkQueueEndDebugUtilsLabelEXT(
    VkQueue queue);
```

## Parameters

- `queue` is the queue in which a debug label region should be closed.

## Description

The calls to [vkQueueBeginDebugUtilsLabelEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueueBeginDebugUtilsLabelEXT.html) and [vkQueueEndDebugUtilsLabelEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueueEndDebugUtilsLabelEXT.html) **must** be matched and balanced.

### Valid Usage

- There **must** be an outstanding `vkQueueBeginDebugUtilsLabelEXT` command prior to the `vkQueueEndDebugUtilsLabelEXT` on the queue

### Host Synchronization

- Host access to `queue` **must** be externally synchronized if it was not created with [VK\_DEVICE\_QUEUE\_CREATE\_INTERNALLY\_SYNCHRONIZED\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateFlagBits.html)

### Command Properties

- **Command Buffer Levels** -
- **Render Pass Scope** -
- **Video Coding Scope** -
- **Supported Queue Types** Any
- **Command Type** -

## See Also

[VK\_EXT\_debug\_utils](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_debug_utils.html), [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html)
