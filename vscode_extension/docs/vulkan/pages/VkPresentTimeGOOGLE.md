[**VkPresentTimeGOOGLE**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentTimeGOOGLE.html) — The earliest time an image should be presented

The `VkPresentTimeGOOGLE` structure is defined as:

```c
// Provided by VK_GOOGLE_display_timing
typedef struct VkPresentTimeGOOGLE {
    uint32_t presentID;
    uint64_t desiredPresentTime;
} VkPresentTimeGOOGLE;
```

## Members

- `presentID` is an application-provided identification value, that **can** be used with the results of [vkGetPastPresentationTimingGOOGLE](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPastPresentationTimingGOOGLE.html), in order to uniquely identify this present. In order to be useful to the application, it **should** be unique within some period of time that is meaningful to the application.
- `desiredPresentTime` specifies that the image given **should** not be displayed to the user any earlier than this time. `desiredPresentTime` is a time in nanoseconds, relative to a monotonically-increasing clock (e.g. `CLOCK_MONOTONIC` (see clock\_gettime(2)) on Android and Linux). A value of zero specifies that the presentation engine **may** display the image at any time. This is useful when the application desires to provide `presentID`,

## Description

```
but does not need a specific pname:desiredPresentTime.
```

## See Also

[VK\_GOOGLE\_display\_timing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_GOOGLE_display_timing.html), [VkPresentTimesInfoGOOGLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentTimesInfoGOOGLE.html)
