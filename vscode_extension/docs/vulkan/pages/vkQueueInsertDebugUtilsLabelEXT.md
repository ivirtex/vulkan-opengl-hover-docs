[**vkQueueInsertDebugUtilsLabelEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueueInsertDebugUtilsLabelEXT.html) — Insert a label into a queue

A single label can be inserted into a queue by calling:

```c
// Provided by VK_EXT_debug_utils
void vkQueueInsertDebugUtilsLabelEXT(
    VkQueue queue,
    const VkDebugUtilsLabelEXT* pLabelInfo);
```

## Parameters

- `queue` is the queue into which a debug label will be inserted.
- `pLabelInfo` is a pointer to a [VkDebugUtilsLabelEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsLabelEXT.html) structure specifying parameters of the label to insert.

### Host Synchronization

- Host access to `queue` **must** be externally synchronized if it was not created with [VK\_DEVICE\_QUEUE\_CREATE\_INTERNALLY\_SYNCHRONIZED\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateFlagBits.html)

### Command Properties

- **Command Buffer Levels** -
- **Render Pass Scope** -
- **Video Coding Scope** -
- **Supported Queue Types** Any
- **Command Type** -

## See Also

[VK\_EXT\_debug\_utils](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_debug_utils.html), [VkDebugUtilsLabelEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsLabelEXT.html), [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html)
