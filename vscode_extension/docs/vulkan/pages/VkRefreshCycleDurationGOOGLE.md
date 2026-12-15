[**VkRefreshCycleDurationGOOGLE**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRefreshCycleDurationGOOGLE.html) — Structure containing the RC duration of a display

The `VkRefreshCycleDurationGOOGLE` structure is defined as:

```c
// Provided by VK_GOOGLE_display_timing
typedef struct VkRefreshCycleDurationGOOGLE {
    uint64_t refreshDuration;
} VkRefreshCycleDurationGOOGLE;
```

## Members

- `refreshDuration` is the number of nanoseconds from the start of one refresh cycle to the next.

## See Also

[VK\_GOOGLE\_display\_timing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_GOOGLE_display_timing.html), [vkGetRefreshCycleDurationGOOGLE](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetRefreshCycleDurationGOOGLE.html)
