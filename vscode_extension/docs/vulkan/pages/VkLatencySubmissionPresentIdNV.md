[**VkLatencySubmissionPresentIdNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencySubmissionPresentIdNV.html) — Structure used to associate a queue submission with an application-rendered frame

The [VkLatencySubmissionPresentIdNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencySubmissionPresentIdNV.html) structure is defined as:

```c
// Provided by VK_NV_low_latency2
typedef struct VkLatencySubmissionPresentIdNV {
    VkStructureType sType;
    const void* pNext;
    uint64_t presentID;
} VkLatencySubmissionPresentIdNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `presentID` is the application-defined identifier of the application-rendered frame that this submission belongs to. It is not related to presentIds passed via [VkPresentIdKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentIdKHR.html)::`pPresentIds` or [VkPresentId2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentId2KHR.html)::`pPresentIds`.

## Description

If the implicit submission attribution rules defined in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#low-latency2-frame-attribution](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#low-latency2-frame-attribution) are not sufficient, an application **can** associate submissions with application-rendered frames by chaining `VkLatencySubmissionPresentIdNV` to its `vkQueueSubmit` or `vkQueueSubmit2` calls. A non-zero `presentID` passed via `VkLatencySubmissionPresentIdNV` **must** be greater than or equal to any non-zero `presentID` previously passed via `VkLatencySubmissionPresentIdNV` on the same queue.

A logical device enters *explicit submission attribution* mode when any queue on that device receives a `VkLatencySubmissionPresentIdNV` with a non-zero `presentID`. While a device is in explicit submission attribution mode, each `vkQueueSubmit` or `vkQueueSubmit2` call will be associated with the `presentID` value of the first of these rules to apply:

- The `presentID` in `VkLatencySubmissionPresentIdNV` chained to the submission, if non-zero.
- The most recent `presentID` passed via `VkLatencySubmissionPresentIdNV` on the same queue, if non-zero.
- The maximum `presentID` previously passed via `VkLatencySubmissionPresentIdNV` on the device.

A `vkQueueSubmit` or `vkQueueSubmit2` call that chains `VkLatencySubmissionPresentIdNV` with a `presentID` of zero clears the tracked `presentID` for that queue. The device will exit explicit submission attribution mode when all queues' tracked `presentID` values have been cleared. It will then return to using the implicit attribution rules.

Explicit submission attribution is only respected by implementations advertising support for `VK_NV_low_latency2` with a [VkExtensionProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtensionProperties.html)::`specVersion` greater than or equal to 3. Implementations advertising a lower `specVersion` ignore `VkLatencySubmissionPresentIdNV`, so applications **should** verify the advertised `specVersion` before relying on explicit submission attribution.

> Most applications do not need to pass `VkLatencySubmissionPresentIdNV`. The implicit rules described in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#low-latency2-frame-attribution](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#low-latency2-frame-attribution) are sufficient for the vast majority of applications.

## See Also

[VK\_NV\_low\_latency2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_low_latency2.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
