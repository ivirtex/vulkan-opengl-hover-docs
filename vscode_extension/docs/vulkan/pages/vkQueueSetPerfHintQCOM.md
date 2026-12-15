[**vkQueueSetPerfHintQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueueSetPerfHintQCOM.html) — Set a performance hint on a queue

To set a performance hint on a [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html) object, call:

```c
// Provided by VK_QCOM_queue_perf_hint
VkResult vkQueueSetPerfHintQCOM(
    VkQueue queue,
    const VkPerfHintInfoQCOM* pPerfHintInfo);
```

## Parameters

- `queue` is the queue to set the performance hint on.
- `pPerfHintInfo` is a pointer to a [VkPerfHintInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintInfoQCOM.html) structure, describing the performance hint to set.

### Valid Usage

- The [`queuePerfHint`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-queuePerfHint) feature **must** be enabled
- `queue` **must** support at least one of the queue types specified in [VkPhysicalDeviceQueuePerfHintPropertiesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceQueuePerfHintPropertiesQCOM.html)::`supportedQueues`

### Host Synchronization

- Host access to `queue` **must** be externally synchronized if it was not created with [VK\_DEVICE\_QUEUE\_CREATE\_INTERNALLY\_SYNCHRONIZED\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateFlagBits.html)

### Command Properties

- **Command Buffer Levels** -
- **Render Pass Scope** -
- **Video Coding Scope** -
- **Supported Queue Types** Any
- **Command Type** -

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_DEVICE_LOST`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_QCOM\_queue\_perf\_hint](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_queue_perf_hint.html), [VkPerfHintInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintInfoQCOM.html), [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html)
