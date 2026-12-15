[**MTLDevice_id**](https://docs.vulkan.org/refpages/latest/refpages/source/MTLDevice_id.html) — Metal MTLDevice type reference

The type `id<MTLDevice>` is defined in Apple’s Metal framework, but to remove an unnecessary compile time dependency, an incomplete type definition of [MTLDevice\_id](https://docs.vulkan.org/refpages/latest/refpages/source/MTLDevice_id.html) is provided in the Vulkan headers:

```c
// Provided by VK_EXT_metal_objects
#ifdef __OBJC__
@protocol MTLDevice;
typedef __unsafe_unretained id<MTLDevice> MTLDevice_id;
#else
typedef void* MTLDevice_id;
#endif
```

## See Also

[VK\_EXT\_metal\_objects](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_metal_objects.html)
