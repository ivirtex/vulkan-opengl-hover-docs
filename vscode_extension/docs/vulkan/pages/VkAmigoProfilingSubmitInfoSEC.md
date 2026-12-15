[**VkAmigoProfilingSubmitInfoSEC**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAmigoProfilingSubmitInfoSEC.html) — Stub description of VkAmigoProfilingSubmitInfoSEC

There is currently no specification language written for this type. This section acts only as placeholder and to avoid dead links in the Specification and reference pages.

```c
// Provided by VK_SEC_amigo_profiling
typedef struct VkAmigoProfilingSubmitInfoSEC {
    VkStructureType sType;
    const void* pNext;
    uint64_t firstDrawTimestamp;
    uint64_t swapBufferTimestamp;
} VkAmigoProfilingSubmitInfoSEC;
```

## See Also

[VK\_SEC\_amigo\_profiling](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SEC_amigo_profiling.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
