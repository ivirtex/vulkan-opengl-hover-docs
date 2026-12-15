[**vkReleaseProfilingLockKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkReleaseProfilingLockKHR.html) — Releases the profiling lock

To release the profiling lock, call:

```c
// Provided by VK_KHR_performance_query
void vkReleaseProfilingLockKHR(
    VkDevice device);
```

## Parameters

- `device` is the logical device to cease profiling on.

### Valid Usage

- The profiling lock of `device` **must** have been held via a previous successful call to [vkAcquireProfilingLockKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkAcquireProfilingLockKHR.html)

## See Also

[VK\_KHR\_performance\_query](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_performance_query.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
